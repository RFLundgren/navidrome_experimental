package model

import (
	"context"
	"fmt"
	"iter"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/model/id"
)

// Folder represents a folder in the library. Its path is relative to the library root.
// ALWAYS use NewFolder to create a new instance.
type Folder struct {
	ID              string       `structs:"id" db:"id" json:"id"`
	LibraryID       int          `structs:"library_id" db:"library_id" json:"libraryId"`
	LibraryPath     string       `structs:"-" json:"-" db:"library_path" hash:"ignore"`
	Path            string       `structs:"path" db:"path" json:"path"`
	Name            string       `structs:"name" db:"name" json:"name"`
	ParentID        string       `structs:"parent_id" db:"parent_id" json:"parentId"`
	NumAudioFiles   int          `structs:"num_audio_files" db:"num_audio_files" json:"numAudioFiles"`
	NumPlaylists    int          `structs:"num_playlists" db:"num_playlists" json:"numPlaylists"`
	ImageFiles      []string     `structs:"-" db:"-" json:"imageFiles"`
	ImagesUpdatedAt time.Time    `structs:"images_updated_at" db:"images_updated_at" json:"imagesUpdatedAt"`
	LyricsFiles     []string     `structs:"-" db:"-" json:"-"` // nil if the folder was not scanned for lyrics files yet
	Hash            string       `structs:"hash" db:"hash" json:"hash"`
	Missing         bool         `structs:"missing" db:"missing" json:"missing"`
	UpdatedAt       time.Time    `structs:"updated_at" db:"updated_at" json:"updatedAt"`
	CreatedAt       time.Time    `structs:"created_at" db:"created_at" json:"createdAt"`
	Breadcrumbs     []Breadcrumb `structs:"-" json:"breadcrumbs" db:"-"`

	// NumSubfolders is populated at read time with the number of folders directly inside this one.
	NumSubfolders int `structs:"-" db:"-" json:"numSubfolders"`

	// AssociatedArtist* is populated at read time when a physical folder can be
	// mapped unambiguously to an artist in the same library. It is derived data
	// and is never persisted in the folder table.
	AssociatedArtistID   string `structs:"-" db:"-" json:"artistId,omitempty"`
	AssociatedArtistName string `structs:"-" db:"-" json:"artistName,omitempty"`
}

type Breadcrumb struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (f Folder) AbsolutePath() string {
	return filepath.Join(f.LibraryPath, f.Path, f.Name)
}

func (f Folder) String() string {
	return f.AbsolutePath()
}

func (f Folder) CoverArtID() ArtworkID {
	return artworkIDFromFolder(f)
}

// relFolderPath returns folderPath relative to the library root, using forward slashes and no
// leading or trailing slash. The root folder is "".
func relFolderPath(lib Library, folderPath string) string {
	// 1. Normalize all slashes to /
	folderPath = strings.ReplaceAll(folderPath, "\\", "/")
	libPath := strings.ReplaceAll(lib.Path, "\\", "/")

	for strings.Contains(folderPath, "//") {
		folderPath = strings.ReplaceAll(folderPath, "//", "/")
	}
	for strings.Contains(libPath, "//") {
		libPath = strings.ReplaceAll(libPath, "//", "/")
	}

	// 2. Remove library prefix if present
	folderPath = strings.TrimPrefix(folderPath, libPath)

	// 3. Clean and trim slashes ONLY (preserving dots in names)
	folderPath = path.Clean(folderPath)
	folderPath = strings.Trim(folderPath, "/")

	// 4. Root folder should always be ""
	if folderPath == "." {
		folderPath = ""
	}
	return folderPath
}

func FolderID(lib Library, folderPath string) string {
	return folderIDFromRel(lib, relFolderPath(lib, folderPath))
}

// folderIDFromRel hashes a path that is already relative to the library root.
func folderIDFromRel(lib Library, relPath string) string {
	return id.NewHash(fmt.Sprintf("%d:%s", lib.ID, relPath))
}

func NewFolder(lib Library, folderPath string) *Folder {
	// The library prefix of an absolute path must go before any slash trimming.
	folderPath = relFolderPath(lib, folderPath)

	newID := folderIDFromRel(lib, folderPath)
	dir, name := path.Split(folderPath)
	dir = path.Clean(dir)

	var parentID string
	if folderPath == "" {
		dir = ""
		name = "."
		parentID = "" // Root folder
	} else {
		parentID = folderIDFromRel(lib, relFolderPath(Library{ID: lib.ID}, dir))
	}

	f := &Folder{
		LibraryID:       lib.ID,
		ID:              newID,
		Path:            dir,
		Name:            name,
		ParentID:        parentID,
		ImageFiles:      []string{},
		LyricsFiles:     []string{},
		UpdatedAt:       time.Now(),
		CreatedAt:       time.Now(),
		ImagesUpdatedAt: time.Time{},
	}
	return f
}

type Folders []Folder

type FolderCursor iter.Seq2[Folder, error]

type FolderUpdateInfo struct {
	UpdatedAt       time.Time
	Hash            string
	ImageFiles      []string
	ImagesUpdatedAt time.Time
}

type FolderRepository interface {
	rest.Repository[Folder]
	Get(ctx context.Context, id string) (*Folder, error)
	GetByPath(ctx context.Context, lib Library, path string) (*Folder, error)
	GetAll(ctx context.Context, options ...QueryOptions) (Folders, error)
	CountAll(ctx context.Context, options ...QueryOptions) (int64, error)
	GetFolderUpdateInfo(ctx context.Context, lib Library, targetPaths ...string) (map[string]FolderUpdateInfo, error)
	// HasAudioOutsideFolders reports whether any folder in parent's subtree
	// (including parent itself) contains audio files and is not one of the
	// given folder IDs.
	HasAudioOutsideFolders(ctx context.Context, parent Folder, excludeFolderIDs []string) (bool, error)
	Put(ctx context.Context, f *Folder) error
	MarkMissing(ctx context.Context, missing bool, ids ...string) error
	GetTouchedWithPlaylists(ctx context.Context) (FolderCursor, error)
	// GetAllWithPlaylists returns all non-missing folders with playlists, ignoring
	// the scan-timestamp gate used by GetTouchedWithPlaylists.
	GetAllWithPlaylists(ctx context.Context) (FolderCursor, error)
}
