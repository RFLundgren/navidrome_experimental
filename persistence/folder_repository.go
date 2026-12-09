package persistence

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/slice"
	"github.com/pocketbase/dbx"
)

type folderRepository struct {
	sqlRepository
}

type dbFolder struct {
	model.Folder `structs:",flatten"`
	DBImageFiles string `db:"image_files" structs:"image_files"`
	LibraryPath  string `structs:"-" db:"library_path"`
	LibraryName  string `structs:"-" db:"library_name"`
}

func (f *dbFolder) PostScan() error {
	var err error
	if f.DBImageFiles != "" {
		if err = json.Unmarshal([]byte(f.DBImageFiles), &f.Folder.ImageFiles); err != nil {
			return fmt.Errorf("parsing folder image files from db: %w", err)
		}
	}
	return nil
}

func (f *dbFolder) PostMapArgs(args map[string]any) error {
	imgFiles := "[]"
	if f.Folder.ImageFiles != nil {
		b, err := json.Marshal(f.Folder.ImageFiles)
		if err != nil {
			return fmt.Errorf("marshalling image files: %w", err)
		}
		imgFiles = string(b)
	}
	args["image_files"] = imgFiles
	return nil
}

type dbFolders []dbFolder

func (fs dbFolders) toModels() model.Folders {
	return slice.Map(fs, func(f dbFolder) model.Folder { return f.Folder })
}

func newFolderRepository(ctx context.Context, db dbx.Builder) model.FolderRepository {
	r := &folderRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "folder"
	r.registerModel(&model.Folder{}, map[string]filterFunc{
		"id":         idFilter("folder"),
		"name":       func(_ string, v any) Sqlizer { return Like{"folder.name": "%" + fmt.Sprintf("%v", v) + "%"} },
		"parent_id":  eqFilter,
		"library_id": libraryIdFilter,
		"missing":    booleanFilter,
	})
	// parent_id="" identifies a library's root folder - a real, meaningful filter value,
	// not an absent one. Without this, parseRestFilters would silently drop the filter and
	// the query would fall through to "first folder row for this library" instead.
	r.allowEmptyFilterValue("parent_id")
	r.setSortMappings(map[string]string{
		"name":         "folder.name",
		"path":         "folder.path",
		"library_name": "library.name",
	})
	return r
}

func (r *folderRepository) Count(options ...rest.QueryOptions) (int64, error) {
	return r.CountAll(r.parseRestOptions(r.ctx, options...))
}

func (r *folderRepository) Read(id string) (any, error) {
	return r.Get(id)
}

func (r *folderRepository) ReadAll(options ...rest.QueryOptions) (any, error) {
	return r.GetAll(r.parseRestOptions(r.ctx, options...))
}

func (r *folderRepository) EntityName() string {
	return "folder"
}

func (r *folderRepository) NewInstance() any {
	return &model.Folder{}
}

func (r folderRepository) selectFolder(options ...model.QueryOptions) SelectBuilder {
	sql := r.newSelect(options...).Columns("folder.*", "library.path as library_path", "library.name as library_name").
		Join("library on library.id = folder.library_id")
	return r.applyLibraryFilter(sql)
}

func (r folderRepository) populateBreadcrumbs(f *model.Folder, libPath, libName string) {
	f.LibraryPath = libPath
	lib := model.Library{ID: f.LibraryID, Path: libPath, Name: libName}
	libIDStr := strconv.Itoa(lib.ID)
	f.Breadcrumbs = []model.Breadcrumb{
		{ID: libIDStr, Name: lib.Name},
	}

	// Folder.Path stores the *parent* path and Folder.Name stores the current
	// directory name. Breadcrumbs must therefore be built from both. Using only
	// f.Path makes every breadcrumb trail lag exactly one level behind.
	if (f.Path == "" || f.Path == ".") && (f.Name == "" || f.Name == ".") {
		return
	}

	fullPath := f.Name
	if f.Path != "" && f.Path != "." {
		fullPath = strings.Trim(f.Path, "/") + "/" + f.Name
	}

	parts := strings.Split(strings.Trim(fullPath, "/"), "/")
	currentPath := ""
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		if currentPath == "" {
			currentPath = part
		} else {
			currentPath = currentPath + "/" + part
		}
		f.Breadcrumbs = append(f.Breadcrumbs, model.Breadcrumb{
			ID:   model.FolderID(lib, currentPath),
			Name: part,
		})
	}
}

func (r folderRepository) Get(id string) (*model.Folder, error) {
	if !r.hasFeaturePermission(model.FeatureFolders) {
		return nil, model.ErrNotFound
	}
	sq := r.selectFolder().Where(Eq{"folder.id": id})
	var res dbFolder
	err := r.queryOne(sq, &res)
	if err == nil {
		r.populateBreadcrumbs(&res.Folder, res.LibraryPath, res.LibraryName)
		err = r.populateAssociatedArtists([]*model.Folder{&res.Folder})
	}
	return &res.Folder, err
}

func (r folderRepository) GetByPath(lib model.Library, path string) (*model.Folder, error) {
	id := model.NewFolder(lib, path).ID
	return r.Get(id)
}

func (r folderRepository) GetAll(opt ...model.QueryOptions) (model.Folders, error) {
	if !r.hasFeaturePermission(model.FeatureFolders) {
		return model.Folders{}, nil
	}
	sq := r.selectFolder(opt...)
	var res dbFolders
	err := r.queryAll(sq, &res)
	if err != nil {
		return nil, err
	}
	for i := range res {
		r.populateBreadcrumbs(&res[i].Folder, res[i].LibraryPath, res[i].LibraryName)
	}
	if err := r.populateSubfolderCounts(res); err != nil {
		return nil, err
	}
	return res.toModels(), nil
}

// populateSubfolderCounts sets the number of folders directly inside each folder, using one query for the whole page.
func (r folderRepository) populateSubfolderCounts(folders dbFolders) error {
	if len(folders) == 0 {
		return nil
	}
	ids := make([]string, len(folders))
	for i := range folders {
		ids[i] = folders[i].ID
	}
	var counts []struct {
		ParentID      string `db:"parent_id"`
		NumSubfolders int    `db:"num_subfolders"`
	}
	query := Select("parent_id", "COUNT(*) AS num_subfolders").From("folder").
		Where(Eq{"parent_id": ids, "missing": false}).GroupBy("parent_id")
	if err := r.queryAll(query, &counts); err != nil {
		return err
	}
	byParent := make(map[string]int, len(counts))
	for _, c := range counts {
		byParent[c.ParentID] = c.NumSubfolders
	}
	for i := range folders {
		folders[i].NumSubfolders = byParent[folders[i].ID]
	}
	return nil
}

// populateAssociatedArtists annotates the current physical folder when it maps
// unambiguously to a real artist in the same library. This deliberately uses
// the folder parent_id tree instead of reconstructing paths, matching the
// proven Subsonic physical-folder resolver.
func (r folderRepository) populateAssociatedArtists(folders []*model.Folder) error {
	for _, folder := range folders {
		if folder == nil {
			continue
		}

		folder.AssociatedArtistID = ""
		folder.AssociatedArtistName = ""

		type artistMatch struct {
			ArtistID   string `db:"artist_id"`
			ArtistName string `db:"artist_name"`
		}

		query := Select(
			"DISTINCT artist.id AS artist_id",
			"artist.name AS artist_name",
		).Prefix(`WITH RECURSIVE folder_tree(id) AS (
			SELECT id
			FROM folder
			WHERE id = ? AND library_id = ? AND missing = 0
			UNION ALL
			SELECT child.id
			FROM folder child
			JOIN folder_tree parent ON child.parent_id = parent.id
			WHERE child.library_id = ? AND child.missing = 0
		)`, folder.ID, folder.LibraryID, folder.LibraryID).
			From("artist").
			Join("library_artist ON library_artist.artist_id = artist.id").
			Where(Eq{
				"library_artist.library_id": folder.LibraryID,
				"artist.missing":            false,
			}).
			Where(Expr("artist.name = ? COLLATE NOCASE", folder.Name)).
			Where(Expr(`EXISTS (
				SELECT 1
				FROM media_file mf
				JOIN media_file_artists mfa ON mfa.media_file_id = mf.id
				WHERE mf.folder_id IN (SELECT id FROM folder_tree)
				  AND mf.library_id = ?
				  AND mf.missing = 0
				  AND mfa.artist_id = artist.id
				  AND mfa.role IN ('artist', 'albumartist')
			)`, folder.LibraryID))

		var matches []artistMatch
		if err := r.queryAll(query, &matches); err != nil {
			return err
		}
		if len(matches) != 1 {
			continue
		}

		folder.AssociatedArtistID = matches[0].ArtistID
		folder.AssociatedArtistName = matches[0].ArtistName
	}
	return nil
}

func (r folderRepository) CountAll(opt ...model.QueryOptions) (int64, error) {
	if !r.hasFeaturePermission(model.FeatureFolders) {
		return 0, nil
	}
	query := r.newSelect()
	query = r.applyLibraryFilter(query)
	return r.count(query, opt...)
}

func (r folderRepository) GetFolderUpdateInfo(lib model.Library, targetPaths ...string) (map[string]model.FolderUpdateInfo, error) {
	if len(targetPaths) == 0 {
		return r.getFolderUpdateInfoAll(lib)
	}
	for _, targetPath := range targetPaths {
		if targetPath == "" || targetPath == "." {
			return r.getFolderUpdateInfoAll(lib)
		}
	}
	const batchSize = 100
	result := make(map[string]model.FolderUpdateInfo)
	for batch := range slices.Chunk(targetPaths, batchSize) {
		batchResult, err := r.getFolderUpdateInfoBatch(lib, batch)
		if err != nil {
			return nil, err
		}
		maps.Copy(result, batchResult)
	}
	return result, nil
}

func (r folderRepository) getFolderUpdateInfoAll(lib model.Library) (map[string]model.FolderUpdateInfo, error) {
	where := And{
		Eq{"library_id": lib.ID},
		Eq{"missing": false},
	}
	return r.queryFolderUpdateInfo(where)
}

func (r folderRepository) getFolderUpdateInfoBatch(lib model.Library, targetPaths []string) (map[string]model.FolderUpdateInfo, error) {
	where := And{
		Eq{"library_id": lib.ID},
		Eq{"missing": false},
	}
	folderIDs := make([]string, 0, len(targetPaths))
	pathConditions := make(Or, 0, len(targetPaths)*2)
	for _, targetPath := range targetPaths {
		// Slash-form like the stored paths; filepath.Clean would backslash them on Windows.
		cleanPath := path.Clean(strings.TrimPrefix(targetPath, "/"))

		// Include the target folder itself by ID
		folderIDs = append(folderIDs, model.FolderID(lib, cleanPath))
		pathConditions = append(pathConditions, Eq{"path": cleanPath})
		pathConditions = append(pathConditions, Like{"path": cleanPath + "/%"})
	}
	if len(folderIDs) > 0 {
		where = append(where, Or{Eq{"id": folderIDs}, pathConditions})
	} else if len(pathConditions) > 0 {
		where = append(where, pathConditions)
	}
	return r.queryFolderUpdateInfo(where)
}

func (r folderRepository) queryFolderUpdateInfo(where And) (map[string]model.FolderUpdateInfo, error) {
	sq := r.newSelect().Columns("id", "updated_at", "hash", "image_files", "images_updated_at").Where(where)
	var res []struct {
		ID              string
		UpdatedAt       time.Time
		Hash            string
		ImageFiles      string
		ImagesUpdatedAt time.Time
	}
	err := r.queryAll(sq, &res)
	if err != nil {
		return nil, err
	}
	m := make(map[string]model.FolderUpdateInfo, len(res))
	for _, f := range res {
		info := model.FolderUpdateInfo{UpdatedAt: f.UpdatedAt, Hash: f.Hash, ImagesUpdatedAt: f.ImagesUpdatedAt}
		if f.ImageFiles != "" {
			if err := json.Unmarshal([]byte(f.ImageFiles), &info.ImageFiles); err != nil {
				return nil, fmt.Errorf("parsing folder image_files: %w", err)
			}
		}
		m[f.ID] = info
	}
	return m, nil
}

// subtreePathChunkSize bounds how many paths one folderSubtreeFilter may expand into: each adds
// 3 OR terms, and SQLite rejects an expression tree deeper than 1000 (measured: 166 paths).
const subtreePathChunkSize = 100

// folderSubtreeFilter matches the folders at the given library-relative paths and all their
// descendants. A path of "" or "." selects the whole library, so it drops the path conditions.
func folderSubtreeFilter(lib model.Library, paths []string) Sqlizer {
	conds := make(Or, 0, len(paths)*3)
	for _, p := range paths {
		// Paths are io/fs slash-form; filepath.Clean would backslash them on Windows.
		cleanPath := path.Clean(strings.TrimPrefix(p, "/"))
		if cleanPath == "." {
			return And{Eq{"folder.library_id": lib.ID}, Eq{"folder.missing": false}}
		}
		conds = append(conds,
			Eq{"folder.id": model.FolderID(lib, cleanPath)},
			// Direct children have path = cleanPath; deeper descendants match the prefix
			Eq{"folder.path": cleanPath},
			Expr(`folder.path LIKE ? ESCAPE '\'`, escapeLikePrefix(cleanPath)+"/%"),
		)
	}
	return And{Eq{"folder.library_id": lib.ID}, Eq{"folder.missing": false}, conds}
}

// HasAudioOutsideFolders reports whether any folder in parent's subtree
// (including parent itself) contains audio files and is not one of the given
// folder IDs. LIKE wildcards in the parent path are escaped, so it is always
// matched as a literal prefix.
func (r folderRepository) HasAudioOutsideFolders(parent model.Folder, excludeFolderIDs []string) (bool, error) {
	if parent.NumAudioFiles > 0 {
		return true, nil
	}
	parentPath := strings.TrimPrefix(path.Join(parent.Path, parent.Name), "/")
	return r.exists(And{
		Eq{"library_id": parent.LibraryID, "missing": false},
		Gt{"num_audio_files": 0},
		NotEq{"id": excludeFolderIDs},
		Or{
			// Direct children have path = parentPath; deeper descendants match the prefix
			Eq{"path": parentPath},
			Expr(`path LIKE ? ESCAPE '\'`, escapeLikePrefix(parentPath)+"/%"),
		},
	})
}

// escapeLikePrefix escapes SQL LIKE wildcards so a string can be used as a
// literal prefix in a LIKE pattern (with ESCAPE '\').
func escapeLikePrefix(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (r folderRepository) Put(f *model.Folder) error {
	dbf := dbFolder{Folder: *f}
	_, err := r.put(dbf.ID, &dbf)
	return err
}

func (r folderRepository) MarkMissing(missing bool, ids ...string) error {
	for chunk := range slices.Chunk(ids, 200) {
		sq := Update(r.tableName).
			Set("missing", missing).
			Set("updated_at", time.Now()).
			Where(Eq{"id": chunk})
		_, err := r.executeSQL(sq)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r folderRepository) GetTouchedWithPlaylists() (model.FolderCursor, error) {
	query := r.selectFolder().Where(And{
		Eq{"missing": false},
		Gt{"num_playlists": 0},
		ConcatExpr("folder.updated_at > library.last_scan_at"),
	})
	cursor, err := queryWithStableResults[dbFolder](r.sqlRepository, query)
	if err != nil {
		return nil, err
	}
	return wrapFolderCursor(cursor), nil
}

func (r folderRepository) GetAllWithPlaylists() (model.FolderCursor, error) {
	query := r.selectFolder().Where(And{
		Eq{"missing": false},
		Gt{"num_playlists": 0},
	})
	cursor, err := queryWithStableResults[dbFolder](r.sqlRepository, query)
	if err != nil {
		return nil, err
	}
	return wrapFolderCursor(cursor), nil
}

func wrapFolderCursor(cursor iter.Seq2[dbFolder, error]) model.FolderCursor {
	return model.FolderCursor(wrapCursor(cursor, func(f dbFolder) *model.Folder { return &f.Folder }))
}

func (r folderRepository) purgeEmpty(libraryIDs ...int) error {
	sq := Delete(r.tableName).Where(And{
		Eq{"num_audio_files": 0},
		Eq{"num_playlists": 0},
		Eq{"image_files": "[]"},
		ConcatExpr("id not in (select parent_id from folder)"),
		ConcatExpr("id not in (select folder_id from media_file)"),
	})
	if len(libraryIDs) > 0 {
		sq = sq.Where(Eq{"library_id": libraryIDs})
	}
	c, err := r.executeSQL(sq)
	if err != nil {
		return fmt.Errorf("purging empty folders: %w", err)
	}
	if c > 0 {
		log.Debug(r.ctx, "Purging empty folders", "totalDeleted", c)
	}
	return nil
}

var _ model.FolderRepository = (*folderRepository)(nil)
