package core

import (
	"context"
	"fmt"
	"slices"

	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/model"
)

// PluginUnloader defines the interface for unloading disabled plugins.
// This is satisfied by plugins.Manager but defined here to avoid import cycles.
type PluginUnloader interface {
	UnloadDisabledPlugins(ctx context.Context)
}

// User provides business logic for user management with plugin coordination.
type User interface {
	Repository() rest.Repository[model.User]

	// Feature permission operations
	GetUserFeaturePermissions(ctx context.Context, userID string) (map[string]bool, error)
	SetUserFeaturePermissions(ctx context.Context, userID string, permissions map[string]bool) (map[string]bool, error)
}

type userService struct {
	ds   model.DataStore
	repo *userRepositoryWrapper
}

// NewUser creates a new User service
func NewUser(ds model.DataStore, pluginManager PluginUnloader) User {
	return &userService{
		ds: ds,
		repo: &userRepositoryWrapper{
			UserRepository: ds.User(),
			pluginManager:  pluginManager,
		},
	}
}

// Repository returns a REST repository wrapper for user operations.
// The wrapper intercepts Delete operations to coordinate plugin unloading.
func (s *userService) Repository() rest.Repository[model.User] {
	return s.repo
}

type userRepositoryWrapper struct {
	model.UserRepository
	pluginManager PluginUnloader
}

var _ rest.Persistable[model.User] = (*userRepositoryWrapper)(nil)

// Feature permission operations

func (s *userService) GetUserFeaturePermissions(ctx context.Context, userID string) (map[string]bool, error) {
	// Verify user exists
	if _, err := s.ds.User().Get(ctx, userID); err != nil {
		return nil, err
	}
	return s.ds.User().GetUserFeaturePermissions(ctx, userID)
}

func (s *userService) SetUserFeaturePermissions(ctx context.Context, userID string, permissions map[string]bool) (map[string]bool, error) {
	user, err := s.ds.User().Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Admins bypass every feature gate (see persistence.hasFeaturePermission) - don't allow
	// manual restriction that would have no effect and would only confuse the admin UI.
	if user.IsAdmin {
		return nil, fmt.Errorf("%w: cannot restrict feature access for admin users", model.ErrValidation)
	}

	for feature := range permissions {
		if !slices.Contains(model.AllUserFeatures, feature) {
			return nil, fmt.Errorf("%w: unknown feature %q", model.ErrValidation, feature)
		}
	}

	if err := s.ds.User().SetUserFeaturePermissions(ctx, userID, permissions); err != nil {
		return nil, err
	}
	return s.ds.User().GetUserFeaturePermissions(ctx, userID)
}

// Delete unloads plugins even on error: a bulk delete can fail after earlier users were removed
// and their plugins auto-disabled.
func (r *userRepositoryWrapper) Delete(ctx context.Context, ids ...string) error {
	err := r.UserRepository.Delete(ctx, ids...)
	r.pluginManager.UnloadDisabledPlugins(ctx)
	return err
}
