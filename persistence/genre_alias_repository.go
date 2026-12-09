package persistence

import (
	"context"
	"errors"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type genreAliasRepository struct {
	sqlRepository
}

func NewGenreAliasRepository(db dbx.Builder) model.GenreAliasRepository {
	r := &genreAliasRepository{}
	r.db = db
	r.registerModel(&model.GenreAlias{}, nil)
	return r
}

func (r *genreAliasRepository) isPermitted(ctx context.Context) bool {
	return loggedUser(ctx).IsAdmin
}

func (r *genreAliasRepository) Get(ctx context.Context, id string) (*model.GenreAlias, error) {
	sel := r.newSelect(ctx).Columns("*").Where(Eq{"id": id})
	var res model.GenreAlias
	err := r.queryOne(ctx, sel, &res)
	return &res, err
}

func (r *genreAliasRepository) GetAll(ctx context.Context, options ...model.QueryOptions) (model.GenreAliases, error) {
	sel := r.newSelect(ctx, options...).Columns("*")
	res := model.GenreAliases{}
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

func (r *genreAliasRepository) CountAll(ctx context.Context, options ...model.QueryOptions) (int64, error) {
	return r.count(ctx, r.newSelect(ctx), options...)
}

func (r *genreAliasRepository) Delete(ctx context.Context, ids ...string) error {
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}
	err := r.delete(ctx, Eq{"id": ids})
	if errors.Is(err, model.ErrNotFound) {
		return rest.ErrNotFound
	}
	return err
}

// canonicalOf reports whether name is currently used as another row's alias_name, and if so,
// that row's canonical_name. Used both to flatten chains (resolve a requested canonical target
// through any existing alias) and to detect when a name being merged is itself already an alias.
func (r *genreAliasRepository) canonicalOf(ctx context.Context, name string) (canonical string, isAlias bool, err error) {
	sel := r.newSelect(ctx).Columns("canonical_name").Where(Eq{"alias_name": name})
	var res model.GenreAlias
	err = r.queryOne(ctx, sel, &res)
	if errors.Is(err, model.ErrNotFound) {
		return name, false, nil
	}
	if err != nil {
		return "", false, err
	}
	return res.CanonicalName, true, nil
}

// Put validates and upserts a genre alias. Two invariants keep the mapping always exactly one
// level deep, regardless of the order aliases are created in:
//   - Flatten: if the requested canonical target is itself currently an alias of something else,
//     resolve through to THAT row's canonical name, rather than creating a chain.
//   - Repoint: if the alias being created is currently used as some OTHER row's canonical target,
//     repoint those rows at the new canonical name too, since this name is now itself an alias.
func (r *genreAliasRepository) Put(ctx context.Context, a *model.GenreAlias) error {
	if !r.isPermitted(ctx) {
		return rest.ErrPermissionDenied
	}
	if a.AliasName == a.CanonicalName {
		return errors.New("a genre cannot be merged into itself")
	}

	if resolved, isAlias, err := r.canonicalOf(ctx, a.CanonicalName); err != nil {
		return err
	} else if isAlias {
		a.CanonicalName = resolved
	}
	if a.AliasName == a.CanonicalName {
		return errors.New("a genre cannot be merged into itself")
	}

	repoint := Update(r.tableName).
		Where(Eq{"canonical_name": a.AliasName}).
		Set("canonical_name", a.CanonicalName).
		Set("updated_at", time.Now())
	if _, err := r.executeSQL(ctx, repoint); err != nil {
		return err
	}

	a.UpdatedAt = time.Now()
	if a.ID == "" {
		a.CreatedAt = time.Now()
	}
	_, err := r.put(ctx, a.ID, a)
	return err
}

func (r *genreAliasRepository) Count(ctx context.Context, options ...rest.QueryOptions) (int64, error) {
	return r.count(ctx, r.newSelect(ctx), r.parseRestOptions(ctx, options...))
}

func (r *genreAliasRepository) Read(ctx context.Context, id string) (*model.GenreAlias, error) {
	return r.Get(ctx, id)
}

func (r *genreAliasRepository) ReadAll(ctx context.Context, options ...rest.QueryOptions) ([]model.GenreAlias, error) {
	return r.GetAll(ctx, r.parseRestOptions(ctx, options...))
}

func (r *genreAliasRepository) Save(ctx context.Context, a *model.GenreAlias) (string, error) {
	if err := r.Put(ctx, a); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return "", rest.ErrNotFound
		}
		return "", err
	}
	return a.ID, nil
}

func (r *genreAliasRepository) Update(ctx context.Context, id string, a model.GenreAlias, _ ...string) error {
	a.ID = id
	err := r.Put(ctx, &a)
	if errors.Is(err, model.ErrNotFound) {
		return rest.ErrNotFound
	}
	return err
}

var _ model.GenreAliasRepository = (*genreAliasRepository)(nil)
var _ rest.Repository[model.GenreAlias] = (*genreAliasRepository)(nil)
var _ rest.Persistable[model.GenreAlias] = (*genreAliasRepository)(nil)
