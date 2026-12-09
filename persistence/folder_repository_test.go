package persistence

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/utils/slice"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pocketbase/dbx"
)

var _ = Describe("FolderRepository", func() {
	var repo model.FolderRepository
	var ctx context.Context
	var conn *dbx.DB
	var testLib, otherLib model.Library

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: "userid"})
		conn = GetDBXBuilder()
		repo = newFolderRepository(conn)

		// Use existing library ID 1 from test fixtures
		libRepo := NewLibraryRepository(conn)
		lib, err := libRepo.Get(ctx, 1)
		Expect(err).ToNot(HaveOccurred())
		testLib = *lib

		// Create a second library with its own folder to verify isolation
		otherLib = model.Library{Name: "Other Library", Path: "/other/path"}
		Expect(libRepo.Put(ctx, &otherLib)).To(Succeed())
	})

	AfterEach(func() {
		// Clean up only test folders created by our tests (paths starting with "Test")
		// This prevents interference with fixture data needed by other tests
		_, _ = conn.NewQuery("DELETE FROM folder WHERE library_id = 1 AND path LIKE 'Test%'").Execute()
		_, _ = conn.NewQuery(fmt.Sprintf("DELETE FROM library WHERE id = %d", otherLib.ID)).Execute()
	})

	Describe("folderSubtreeFilter", func() {
		var parent, child, grandchild, other *model.Folder

		matching := func(paths ...string) []string {
			GinkgoHelper()
			folders, err := repo.GetAll(ctx, model.QueryOptions{Filters: folderSubtreeFilter(testLib, paths)})
			Expect(err).ToNot(HaveOccurred())
			return slice.Map(folders, func(f model.Folder) string { return f.ID })
		}

		BeforeEach(func() {
			parent = model.NewFolder(testLib, "TestSubtree")
			child = model.NewFolder(testLib, "TestSubtree/Child")
			grandchild = model.NewFolder(testLib, "TestSubtree/Child/Grandchild")
			other = model.NewFolder(testLib, "TestSubtreeOther")
			for _, f := range []*model.Folder{parent, child, grandchild, other} {
				Expect(repo.Put(ctx, f)).To(Succeed())
			}
			DeferCleanup(func() {
				_, _ = conn.NewQuery("DELETE FROM folder WHERE name LIKE 'TestSubtree%' OR path LIKE 'TestSubtree%'").Execute()
			})
		})

		It("matches a folder and all its descendants", func() {
			Expect(matching("TestSubtree")).To(ConsistOf(parent.ID, child.ID, grandchild.ID))
		})

		It("matches the descendants of a nested slash-form path", func() {
			Expect(matching("TestSubtree/Child")).To(ConsistOf(child.ID, grandchild.ID))
		})

		It("matches the whole library for the root path", func() {
			Expect(matching(".")).To(ContainElements(parent.ID, child.ID, grandchild.ID, other.ID))
		})
	})

	Describe("subfolder counts", func() {
		It("counts the folders directly inside each folder, leaving out missing ones", func() {
			parent := model.NewFolder(testLib, "TestCounts")
			child1 := model.NewFolder(testLib, "TestCounts/Child1")
			child2 := model.NewFolder(testLib, "TestCounts/Child2")
			gone := model.NewFolder(testLib, "TestCounts/Gone")
			gone.Missing = true
			grandchild := model.NewFolder(testLib, "TestCounts/Child1/Grandchild")
			DeferCleanup(func() {
				_, _ = conn.NewQuery("DELETE FROM folder WHERE name LIKE 'TestCounts%' OR path LIKE 'TestCounts%'").Execute()
			})
			for _, f := range []*model.Folder{parent, child1, child2, gone, grandchild} {
				Expect(repo.Put(ctx, f)).To(Succeed())
			}

			folders, err := repo.GetAll(ctx, model.QueryOptions{Filters: sq.Eq{"folder.id": []string{parent.ID, child1.ID, child2.ID}}})

			Expect(err).ToNot(HaveOccurred())
			counts := map[string]int{}
			for _, f := range folders {
				counts[f.ID] = f.NumSubfolders
			}
			Expect(counts).To(Equal(map[string]int{parent.ID: 2, child1.ID: 1, child2.ID: 0}))
		})
	})

	Describe("LyricsFiles", func() {
		get := func(f *model.Folder) []string {
			GinkgoHelper()
			Expect(repo.Put(ctx, f)).To(Succeed())
			res, err := repo.Get(ctx, f.ID)
			Expect(err).ToNot(HaveOccurred())
			return res.LyricsFiles
		}

		It("persists the list of lyrics files", func() {
			f := model.NewFolder(testLib, "TestLyrics/Album")
			Expect(get(f)).To(BeEmpty())
			Expect(get(f)).ToNot(BeNil())

			f.LyricsFiles = []string{"01.lrc", "02.txt"}
			Expect(get(f)).To(Equal([]string{"01.lrc", "02.txt"}))
		})

		It("keeps nil for folders not scanned for lyrics files", func() {
			f := model.NewFolder(testLib, "TestLyrics/Legacy")
			f.LyricsFiles = nil
			Expect(get(f)).To(BeNil())
		})
	})

	Describe("GetFolderUpdateInfo", func() {
		Context("with no target paths", func() {
			It("returns all folders in the library", func() {
				// Create test folders with unique names to avoid conflicts
				folder1 := model.NewFolder(testLib, "TestGetLastUpdates/Folder1")
				folder2 := model.NewFolder(testLib, "TestGetLastUpdates/Folder2")

				err := repo.Put(ctx, folder1)
				Expect(err).ToNot(HaveOccurred())
				err = repo.Put(ctx, folder2)
				Expect(err).ToNot(HaveOccurred())

				otherFolder := model.NewFolder(otherLib, "TestOtherLib/Folder")
				err = repo.Put(ctx, otherFolder)
				Expect(err).ToNot(HaveOccurred())

				// Query all folders (no target paths) - should only return folders from testLib
				results, err := repo.GetFolderUpdateInfo(ctx, testLib)
				Expect(err).ToNot(HaveOccurred())
				// Should include folders from testLib
				Expect(results).To(HaveKey(folder1.ID))
				Expect(results).To(HaveKey(folder2.ID))
				// Should NOT include folders from other library
				Expect(results).ToNot(HaveKey(otherFolder.ID))
			})
		})

		Context("with specific target paths", func() {
			It("returns folder info for existing folders", func() {
				// Create test folders with unique names
				folder1 := model.NewFolder(testLib, "TestSpecific/Rock")
				folder2 := model.NewFolder(testLib, "TestSpecific/Jazz")
				folder3 := model.NewFolder(testLib, "TestSpecific/Classical")

				err := repo.Put(ctx, folder1)
				Expect(err).ToNot(HaveOccurred())
				err = repo.Put(ctx, folder2)
				Expect(err).ToNot(HaveOccurred())
				err = repo.Put(ctx, folder3)
				Expect(err).ToNot(HaveOccurred())

				// Query specific paths
				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "TestSpecific/Rock", "TestSpecific/Classical")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(HaveLen(2))

				// Verify folder IDs are in results
				Expect(results).To(HaveKey(folder1.ID))
				Expect(results).To(HaveKey(folder3.ID))
				Expect(results).ToNot(HaveKey(folder2.ID))

				// Verify update info is populated
				Expect(results[folder1.ID].UpdatedAt).ToNot(BeZero())
				Expect(results[folder1.ID].Hash).To(Equal(folder1.Hash))
			})

			It("includes all child folders when querying parent", func() {
				// Create a parent folder with multiple children
				parent := model.NewFolder(testLib, "TestParent/Music")
				child1 := model.NewFolder(testLib, "TestParent/Music/Rock/Queen")
				child2 := model.NewFolder(testLib, "TestParent/Music/Jazz")
				otherParent := model.NewFolder(testLib, "TestParent2/Music/Jazz")

				Expect(repo.Put(ctx, parent)).To(Succeed())
				Expect(repo.Put(ctx, child1)).To(Succeed())
				Expect(repo.Put(ctx, child2)).To(Succeed())

				// Query the parent folder - should return parent and all children
				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "TestParent/Music")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(HaveLen(3))
				Expect(results).To(HaveKey(parent.ID))
				Expect(results).To(HaveKey(child1.ID))
				Expect(results).To(HaveKey(child2.ID))
				Expect(results).ToNot(HaveKey(otherParent.ID))
			})

			It("excludes children from other libraries", func() {
				// Create parent in testLib
				parent := model.NewFolder(testLib, "TestIsolation/Parent")
				child := model.NewFolder(testLib, "TestIsolation/Parent/Child")

				Expect(repo.Put(ctx, parent)).To(Succeed())
				Expect(repo.Put(ctx, child)).To(Succeed())

				// Create similar path in other library
				otherParent := model.NewFolder(otherLib, "TestIsolation/Parent")
				otherChild := model.NewFolder(otherLib, "TestIsolation/Parent/Child")

				Expect(repo.Put(ctx, otherParent)).To(Succeed())
				Expect(repo.Put(ctx, otherChild)).To(Succeed())

				// Query should only return folders from testLib
				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "TestIsolation/Parent")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(HaveLen(2))
				Expect(results).To(HaveKey(parent.ID))
				Expect(results).To(HaveKey(child.ID))
				Expect(results).ToNot(HaveKey(otherParent.ID))
				Expect(results).ToNot(HaveKey(otherChild.ID))
			})

			It("excludes missing children when querying parent", func() {
				// Create parent and children, mark one as missing
				parent := model.NewFolder(testLib, "TestMissingChild/Parent")
				child1 := model.NewFolder(testLib, "TestMissingChild/Parent/Child1")
				child2 := model.NewFolder(testLib, "TestMissingChild/Parent/Child2")
				child2.Missing = true

				Expect(repo.Put(ctx, parent)).To(Succeed())
				Expect(repo.Put(ctx, child1)).To(Succeed())
				Expect(repo.Put(ctx, child2)).To(Succeed())

				// Query parent - should only return parent and non-missing child
				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "TestMissingChild/Parent")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(HaveLen(2))
				Expect(results).To(HaveKey(parent.ID))
				Expect(results).To(HaveKey(child1.ID))
				Expect(results).ToNot(HaveKey(child2.ID))
			})

			It("handles mix of existing and non-existing target paths", func() {
				// Create folders for one path but not the other
				existingParent := model.NewFolder(testLib, "TestMixed/Exists")
				existingChild := model.NewFolder(testLib, "TestMixed/Exists/Child")

				Expect(repo.Put(ctx, existingParent)).To(Succeed())
				Expect(repo.Put(ctx, existingChild)).To(Succeed())

				// Query both existing and non-existing paths
				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "TestMixed/Exists", "TestMixed/DoesNotExist")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(HaveLen(2))
				Expect(results).To(HaveKey(existingParent.ID))
				Expect(results).To(HaveKey(existingChild.ID))
			})

			It("handles empty folder path as root", func() {
				// Test querying for root folder without creating it (fixtures should have one)
				rootFolderID := model.FolderID(testLib, ".")

				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "")
				Expect(err).ToNot(HaveOccurred())
				// Should return the root folder if it exists
				if len(results) > 0 {
					Expect(results).To(HaveKey(rootFolderID))
				}
			})

			It("returns empty map for non-existent folders", func() {
				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "NonExistent/Path")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(BeEmpty())
			})

			It("skips missing folders", func() {
				// Create a folder and mark it as missing
				folder := model.NewFolder(testLib, "TestMissing/Folder")
				folder.Missing = true
				err := repo.Put(ctx, folder)
				Expect(err).ToNot(HaveOccurred())

				results, err := repo.GetFolderUpdateInfo(ctx, testLib, "TestMissing/Folder")
				Expect(err).ToNot(HaveOccurred())
				Expect(results).To(BeEmpty())
			})
		})
	})

	Describe("HasAudioOutsideFolders", func() {
		var albumRoot, disc1, disc2 *model.Folder

		// TestHasAudio/Album/
		// ├── CD1/   (audio, belongs to the album)
		// └── CD2/   (audio, belongs to the album)
		BeforeEach(func() {
			albumRoot = model.NewFolder(testLib, "TestHasAudio/Album")
			disc1 = model.NewFolder(testLib, "TestHasAudio/Album/CD1")
			disc1.NumAudioFiles = 5
			disc2 = model.NewFolder(testLib, "TestHasAudio/Album/CD2")
			disc2.NumAudioFiles = 5
			for _, f := range []*model.Folder{albumRoot, disc1, disc2} {
				Expect(repo.Put(ctx, f)).To(Succeed())
			}
		})

		It("returns false when all audio under the parent belongs to the given folders", func() {
			Expect(repo.HasAudioOutsideFolders(ctx, *albumRoot, []string{disc1.ID, disc2.ID})).To(BeFalse())
		})

		It("returns true when another folder under the parent has audio", func() {
			bonus := model.NewFolder(testLib, "TestHasAudio/Album/Bonus")
			bonus.NumAudioFiles = 1
			Expect(repo.Put(ctx, bonus)).To(Succeed())

			Expect(repo.HasAudioOutsideFolders(ctx, *albumRoot, []string{disc1.ID, disc2.ID})).To(BeTrue())
		})

		It("returns true when the parent itself contains audio files", func() {
			albumRoot.NumAudioFiles = 2

			Expect(repo.HasAudioOutsideFolders(ctx, *albumRoot, []string{disc1.ID, disc2.ID})).To(BeTrue())
		})

		It("ignores audio outside the parent's subtree", func() {
			other := model.NewFolder(testLib, "TestHasAudio/Other Album")
			other.NumAudioFiles = 10
			Expect(repo.Put(ctx, other)).To(Succeed())

			Expect(repo.HasAudioOutsideFolders(ctx, *albumRoot, []string{disc1.ID, disc2.ID})).To(BeFalse())
		})

		It("ignores missing folders", func() {
			gone := model.NewFolder(testLib, "TestHasAudio/Album/Gone")
			gone.NumAudioFiles = 3
			gone.Missing = true
			Expect(repo.Put(ctx, gone)).To(Succeed())

			Expect(repo.HasAudioOutsideFolders(ctx, *albumRoot, []string{disc1.ID, disc2.ID})).To(BeFalse())
		})

		It("does not treat LIKE wildcards in the parent path as patterns", func() {
			// "TestHas_udio" would LIKE-match "TestHasAudio" if "_" were not escaped
			wildcardRoot := model.NewFolder(testLib, "TestHas_udio/Album")
			Expect(repo.Put(ctx, wildcardRoot)).To(Succeed())

			Expect(repo.HasAudioOutsideFolders(ctx, *wildcardRoot, []string{"none"})).To(BeFalse())
		})
	})

	Describe("dbFolder.String", func() {
		It("does not dereference a nil Folder", func() {
			Expect(fmt.Sprint(dbFolder{})).To(Equal("<nil>"))
			Expect(fmt.Sprint(&dbFolder{})).To(Equal("<nil>"))
		})
	})

	Describe("wrapFolderCursor", func() {
		It("does not panic when the cursor yields a dbFolder with nil Folder", func() {
			// Simulate what queryWithStableResults does on the rows.Err() path:
			// it yields a zero-value dbFolder (where Folder is nil) with an error.
			dbErr := errors.New("database is locked")
			cursor := func(yield func(dbFolder, error) bool) {
				var empty dbFolder // Folder pointer is nil
				yield(empty, dbErr)
			}

			// wrapFolderCursor should handle the nil Folder without panicking
			wrappedCursor := wrapFolderCursor(cursor)
			var gotErr error
			Expect(func() {
				for _, err := range wrappedCursor {
					gotErr = err
				}
			}).ToNot(Panic())
			Expect(gotErr).To(HaveOccurred())
			Expect(gotErr.Error()).To(ContainSubstring("unexpected nil model.Folder"))
			Expect(errors.Is(gotErr, dbErr)).To(BeTrue(), "should wrap the original cursor error")
		})

		It("yields folders from a valid cursor", func() {
			folder := &model.Folder{ID: "f1", Name: "Test"}
			cursor := func(yield func(dbFolder, error) bool) {
				yield(dbFolder{Folder: folder}, nil)
			}

			wrappedCursor := wrapFolderCursor(cursor)
			var folders []model.Folder
			for f, err := range wrappedCursor {
				Expect(err).ToNot(HaveOccurred())
				folders = append(folders, f)
			}
			Expect(folders).To(HaveLen(1))
			Expect(folders[0].ID).To(Equal("f1"))
		})
	})

	Describe("rest.Repository", func() {
		It("should implement Count", func() {
			count, err := repo.Count(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(count).To(BeNumerically(">=", 0))
		})

		It("should implement Read", func() {
			folder := model.NewFolder(testLib, "TestRead/Folder")
			Expect(repo.Put(ctx, folder)).To(Succeed())

			res, err := repo.Read(ctx, folder.ID)
			Expect(err).ToNot(HaveOccurred())
			Expect(res.Name).To(Equal("Folder"))
			// Breadcrumbs include the library, every parent, and the current folder.
			breadcrumbs := res.Breadcrumbs
			Expect(breadcrumbs).To(HaveLen(3))
			Expect(breadcrumbs[0].Name).To(Equal(testLib.Name))
			Expect(breadcrumbs[1].Name).To(Equal("TestRead"))
			Expect(breadcrumbs[2].Name).To(Equal("Folder"))
			Expect(breadcrumbs[2].ID).To(Equal(folder.ID))
		})

		It("should implement ReadAll with filtering", func() {
			parent := model.NewFolder(testLib, "TestParent")
			Expect(repo.Put(ctx, parent)).To(Succeed())

			child1 := model.NewFolder(testLib, "TestParent/Child1")
			child2 := model.NewFolder(testLib, "TestParent/Child2")
			other := model.NewFolder(testLib, "Other")
			Expect(repo.Put(ctx, child1)).To(Succeed())
			Expect(repo.Put(ctx, child2)).To(Succeed())
			Expect(repo.Put(ctx, other)).To(Succeed())

			// Filter by parent_id
			options := rest.QueryOptions{
				Filters: map[string]any{"parent_id": parent.ID},
			}
			folders, err := repo.ReadAll(ctx, options)
			Expect(err).ToNot(HaveOccurred())
			Expect(folders).To(HaveLen(2))
			names := slice.Map(folders, func(f model.Folder) string { return f.Name })
			Expect(names).To(ContainElements("Child1", "Child2"))
		})
	})

	Describe("GetAllWithPlaylists", func() {
		It("returns all non-missing folders with playlists, ignoring the scan-timestamp gate", func() {
			withPls := model.NewFolder(testLib, "TestAllPls/WithPls")
			withPls.NumPlaylists = 2
			noPls := model.NewFolder(testLib, "TestAllPls/NoPls")
			noPls.NumPlaylists = 0
			missingWithPls := model.NewFolder(testLib, "TestAllPls/Missing")
			missingWithPls.NumPlaylists = 1
			missingWithPls.Missing = true

			Expect(repo.Put(ctx, withPls)).To(Succeed())
			Expect(repo.Put(ctx, noPls)).To(Succeed())
			Expect(repo.Put(ctx, missingWithPls)).To(Succeed())

			// Force the folder's updated_at to the past so GetTouchedWithPlaylists
			// (which gates on updated_at > last_scan_at) would NOT return it.
			_, err := conn.NewQuery("UPDATE folder SET updated_at = {:t} WHERE id = {:id}").
				Bind(dbx.Params{"t": "2000-01-01 00:00:00", "id": withPls.ID}).Execute()
			Expect(err).ToNot(HaveOccurred())

			var ids []string
			cursor, err := repo.GetAllWithPlaylists(ctx)
			Expect(err).ToNot(HaveOccurred())
			for f, err := range cursor {
				Expect(err).ToNot(HaveOccurred())
				ids = append(ids, f.ID)
			}

			Expect(ids).To(ConsistOf(withPls.ID)) // only the non-missing folder with playlists
		})
	})

	Describe("Feature permission gating", func() {
		var folder *model.Folder
		var gatedUser, ungatedUser *model.User

		// Real, persisted users granted real access to testLib - Get/GetAll/CountAll also apply
		// applyLibraryFilter, so a synthetic context-only user (never actually granted library
		// access in the DB) would be filtered out for that unrelated reason, making these
		// assertions meaningless. Feature-permission state is still set purely via context,
		// matching how it's actually populated per-request (userRepository.selectUserWithLibraries).
		BeforeEach(func() {
			folder = model.NewFolder(testLib, "TestFeatureGating/Folder")
			Expect(repo.Put(ctx, folder)).To(Succeed())

			userRepo := NewUserRepository(conn)

			gatedUser = &model.User{ID: "gated-userid", UserName: "gateduser"}
			gatedUser.NewPassword = "password"
			Expect(userRepo.Put(ctx, gatedUser)).To(Succeed())
			Expect(userRepo.SetUserLibraries(ctx, gatedUser.ID, []int{testLib.ID})).To(Succeed())

			ungatedUser = &model.User{ID: "ungated-userid", UserName: "ungateduser"}
			ungatedUser.NewPassword = "password"
			Expect(userRepo.Put(ctx, ungatedUser)).To(Succeed())
			Expect(userRepo.SetUserLibraries(ctx, ungatedUser.ID, []int{testLib.ID})).To(Succeed())
		})

		AfterEach(func() {
			_, _ = conn.NewQuery("DELETE FROM user WHERE id IN ('gated-userid', 'ungated-userid')").Execute()
		})

		gatedCtx := func() context.Context {
			return request.WithUser(log.NewContext(GinkgoT().Context()), model.User{
				ID: "gated-userid", Libraries: model.Libraries{testLib},
				FeaturePermissions: map[string]bool{model.FeatureFolders: false},
			})
		}

		It("Get returns ErrNotFound when the folders feature is disabled for this user", func() {
			_, err := repo.Get(gatedCtx(), folder.ID)
			Expect(err).To(Equal(model.ErrNotFound))
		})

		It("GetAll returns an empty list when the folders feature is disabled for this user", func() {
			results, err := repo.GetAll(gatedCtx())
			Expect(err).ToNot(HaveOccurred())
			Expect(results).To(BeEmpty())
		})

		It("CountAll returns zero when the folders feature is disabled for this user", func() {
			count, err := repo.CountAll(gatedCtx())
			Expect(err).ToNot(HaveOccurred())
			Expect(count).To(Equal(int64(0)))
		})

		It("admins bypass the gate even when explicitly marked disabled", func() {
			adminCtx := request.WithUser(log.NewContext(GinkgoT().Context()), model.User{
				ID:                 "gated-admin",
				IsAdmin:            true,
				FeaturePermissions: map[string]bool{model.FeatureFolders: false},
			})
			_, err := repo.Get(adminCtx, folder.ID)
			Expect(err).ToNot(HaveOccurred())
		})

		It("does not gate a user with no explicit override (opt-out default)", func() {
			ungatedCtx := request.WithUser(log.NewContext(GinkgoT().Context()), model.User{
				ID: "ungated-userid", Libraries: model.Libraries{testLib},
			})
			_, err := repo.Get(ungatedCtx, folder.ID)
			Expect(err).ToNot(HaveOccurred())
		})
	})
})
