package example_test

import (
	"context"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

	"github.com/uthereal/scheme-generator-psql-go/example/generated"
	"github.com/uthereal/scheme-generator-psql-go/pkg/generator"
)

func Test_Integration_DynamicGeneration(t *testing.T) {
	t.Parallel()

	outDir := filepath.Join(t.TempDir(), "generated")
	err := generator.Run(
		os.DirFS("./migrations"),
		generator.Options{
			PackageName: "generated",
			OutputDir:   outDir,
		},
	)
	require.NoError(t, err, "Dynamic code generation failed")

	entries, err := os.ReadDir(outDir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(outDir, entry.Name()))
		require.NoError(t, err)

		formatted, err := format.Source(raw)
		require.NoError(t, err)
		assert.Equal(t, string(formatted), string(raw))

		lineNo := 0
		for line := range strings.Lines(string(raw)) {
			lineNo++
			clean := strings.TrimRight(line, "\r\n")
			expanded := strings.ReplaceAll(clean, "\t", "    ")
			assert.LessOrEqual(
				t, utf8.RuneCountInString(expanded), 80,
				"Line %d in %s exceeds 80 cols: %q",
				lineNo, entry.Name(), clean,
			)
		}
	}
}

func Test_Integration_RealPostgres_KitchenSink(t *testing.T) {
	t.Parallel()
	ctxTimeout, cancelTimeout := context.WithTimeout(
		t.Context(), 60*time.Second,
	)
	defer cancelTimeout()

	db, cleanup, err := pgContainer.CreateDB(ctxTimeout, t)
	require.NoError(t, err)
	defer cleanup()

	roleQuery := generated.NewAuthRoleQuery(db)
	permQuery := generated.NewAuthPermissionQuery(db)
	userQuery := generated.NewAuthUserQuery(db)
	profQuery := generated.NewAuthProfileQuery(db)
	postQuery := generated.NewContentPostQuery(db)
	tagQuery := generated.NewContentTagQuery(db)
	commentQuery := generated.NewContentCommentQuery(db)
	parentQuery := generated.NewTenantParentQuery(db)
	childQuery := generated.NewTenantChildQuery(db)
	deviceQuery := generated.NewAuthDeviceQuery(db)

	var insertedRole *generated.AuthRole
	var insertedPerm *generated.AuthPermission
	var insertedUser *generated.AuthUser
	var insertedProfile *generated.AuthProfile
	var insertedPost *generated.ContentPost
	var insertedTag *generated.ContentTag
	var insertedParent *generated.TenantParent
	var insertedChild *generated.TenantChild

	if !t.Run(
		"Insert Auth roles, permissions, and M:N link",
		func(t *testing.T) {
			r, err := roleQuery.InsertReturning(
				ctxTimeout,
				generated.AuthRoleMutator{
					Name: contract.Set[string]{
						IsSet: true,
						Value: "Administrator",
					},
				},
			)
			require.NoError(t, err)
			assert.Greater(t, r.ID, int64(0))
			insertedRole = r

			p, err := permQuery.InsertReturning(
				ctxTimeout,
				generated.AuthPermissionMutator{
					Code: contract.Set[string]{
						IsSet: true,
						Value: "admin.all",
					},
				},
			)
			require.NoError(t, err)
			assert.Greater(t, p.ID, int64(0))
			insertedPerm = p

			_, err = db.Exec(
				ctxTimeout,
				`INSERT INTO auth.role_permissions (role_id, permission_id)
			VALUES ($1, $2);`,
				r.ID, p.ID,
			)
			require.NoError(t, err)
		}) {
		t.FailNow()
	}

	if !t.Run(
		"Insert User, Profile (1:1), and Content (Cross-Schema)",
		func(t *testing.T) {
			u, err := userQuery.InsertReturning(
				ctxTimeout,
				generated.AuthUserMutator{
					Email: contract.Set[string]{
						IsSet: true,
						Value: "author@example.com",
					},
					Age: contract.Set[*int32]{
						IsSet: true,
						Value: new(int32(30)),
					},
					Tags: contract.Set[[]string]{
						IsSet: true,
						Value: []string{"developer", "writer"},
					},
					Preferences: contract.Set[[]byte]{
						IsSet: true,
						Value: []byte(`{"dark_mode":true}`),
					},
					Metadata: contract.Set[[]byte]{
						IsSet: true,
						Value: []byte(`{"region":"us"}`),
					},
					Status: contract.Set[generated.AuthUserStatus]{
						IsSet: true,
						Value: generated.AuthUserStatusActive,
					},
					RoleID: contract.Set[*int64]{
						IsSet: true,
						Value: new(insertedRole.ID),
					},
				},
			)
			require.NoError(t, err)
			assert.Greater(t, u.ID, int64(0))
			insertedUser = u

			prof, err := profQuery.InsertReturning(
				ctxTimeout,
				generated.AuthProfileMutator{
					UserID: contract.Set[int64]{
						IsSet: true,
						Value: u.ID,
					},
					Biography: contract.Set[*string]{
						IsSet: true,
						Value: new("Full-stack developer"),
					},
					IsPublic: contract.Set[*bool]{
						IsSet: true,
						Value: new(true),
					},
				},
			)
			require.NoError(t, err)
			assert.Equal(t, u.ID, prof.UserID)
			insertedProfile = prof

			post, err := postQuery.InsertReturning(
				ctxTimeout,
				generated.ContentPostMutator{
					UserID: contract.Set[int64]{
						IsSet: true,
						Value: u.ID,
					},
					Title: contract.Set[string]{
						IsSet: true,
						Value: "Cross-Schema DDL in Postgres",
					},
					Content: contract.Set[string]{
						IsSet: true,
						Value: "PostgreSQL multi-schema relationships.",
					},
				},
			)
			require.NoError(t, err)
			insertedPost = post

			tag, err := tagQuery.InsertReturning(
				ctxTimeout,
				generated.ContentTagMutator{
					Slug: contract.Set[string]{
						IsSet: true,
						Value: "postgresql",
					},
				},
			)
			require.NoError(t, err)
			insertedTag = tag

			_, err = db.Exec(
				ctxTimeout,
				`INSERT INTO content.post_tags (post_id, tag_id)
			VALUES ($1, $2);`,
				post.ID, tag.ID,
			)
			require.NoError(t, err)

			_, err = commentQuery.InsertReturning(
				ctxTimeout,
				generated.ContentCommentMutator{
					PostID: contract.Set[int64]{
						IsSet: true,
						Value: post.ID,
					},
					UserID: contract.Set[int64]{
						IsSet: true,
						Value: u.ID,
					},
					Text: contract.Set[string]{
						IsSet: true,
						Value: "Great article!",
					},
				},
			)
			require.NoError(t, err)
		}) {
		t.FailNow()
	}

	if !t.Run("Insert Composite Key Parent and Child", func(t *testing.T) {
		p, err := parentQuery.InsertReturning(
			ctxTimeout,
			generated.TenantParentMutator{
				TenantID: contract.Set[int32]{
					IsSet: true,
					Value: 100,
				},
				ID: contract.Set[int32]{
					IsSet: true,
					Value: 1,
				},
				Name: contract.Set[*string]{
					IsSet: true,
					Value: new("Engineering Division"),
				},
			},
		)
		require.NoError(t, err)
		insertedParent = p

		c, err := childQuery.InsertReturning(
			ctxTimeout,
			generated.TenantChildMutator{
				ID: contract.Set[int32]{
					IsSet: true,
					Value: 999,
				},
				TenantID: contract.Set[*int32]{
					IsSet: true,
					Value: new(int32(100)),
				},
				ParentID: contract.Set[*int32]{
					IsSet: true,
					Value: new(int32(1)),
				},
			},
		)
		require.NoError(t, err)
		insertedChild = c
	}) {
		t.FailNow()
	}

	t.Run("Eager Load User -> Profile (HasOne)", func(t *testing.T) {
		users, err := userQuery.
			With(generated.Schema.Auth.User.AuthProfile).
			Where(generated.Schema.Auth.User.ID.Eq(insertedUser.ID)).
			Get(ctxTimeout)
		require.NoError(t, err)
		require.Len(t, users, 1)
		require.NotNil(t, users[0].AuthProfile)
		assert.Equal(t, insertedProfile.ID, users[0].AuthProfile.ID)
	})

	t.Run(
		"Eager Load User -> Posts (Cross-Schema HasMany)",
		func(t *testing.T) {
			users, err := userQuery.
				With(generated.Schema.Auth.User.ContentPosts).
				Where(generated.Schema.Auth.User.ID.Eq(insertedUser.ID)).
				Get(ctxTimeout)
			require.NoError(t, err)
			require.Len(t, users, 1)
			require.Len(t, users[0].ContentPosts, 1)
			assert.Equal(t, insertedPost.ID, users[0].ContentPosts[0].ID)
		})

	t.Run(
		"Eager Load Post -> User (Cross-Schema BelongsTo)",
		func(t *testing.T) {
			posts, err := postQuery.
				With(generated.Schema.Content.Post.User).
				Where(generated.Schema.Content.Post.ID.Eq(insertedPost.ID)).
				Get(ctxTimeout)
			require.NoError(t, err)
			require.Len(t, posts, 1)
			require.NotNil(t, posts[0].User)
			assert.Equal(t, insertedUser.Email, posts[0].User.Email)
		})

	t.Run("Eager Load Post -> Tags (M:N BelongsToMany)", func(t *testing.T) {
		posts, err := postQuery.
			With(generated.Schema.Content.Post.Tags).
			Where(generated.Schema.Content.Post.ID.Eq(insertedPost.ID)).
			Get(ctxTimeout)
		require.NoError(t, err)
		require.Len(t, posts, 1)
		require.Len(t, posts[0].Tags, 1)
		assert.Equal(t, insertedTag.Slug, posts[0].Tags[0].Slug)
	})

	t.Run(
		"Eager Load Role -> Permissions (M:N BelongsToMany)",
		func(t *testing.T) {
			roles, err := roleQuery.
				With(generated.Schema.Auth.Role.Permissions).
				Where(generated.Schema.Auth.Role.ID.Eq(insertedRole.ID)).
				Get(ctxTimeout)
			require.NoError(t, err)
			require.Len(t, roles, 1)
			require.Len(t, roles[0].Permissions, 1)
			assert.Equal(t, insertedPerm.Code, roles[0].Permissions[0].Code)
		})

	t.Run("Eager Load Composite Parent -> Children", func(t *testing.T) {
		parents, err := parentQuery.
			With(generated.Schema.Tenant.Parent.Children).
			Where(generated.Schema.Tenant.Parent.ID.Eq(insertedParent.ID)).
			Get(ctxTimeout)
		require.NoError(t, err)
		require.Len(t, parents, 1)
		require.Len(t, parents[0].Children, 1)
		assert.Equal(t, insertedChild.ID, parents[0].Children[0].ID)
	})

	t.Run("Insert and Query Auth Device with UUID columns", func(t *testing.T) {
		deviceID := uuid.New()
		sessionToken := uuid.New()

		insertedDev, err := deviceQuery.InsertReturning(
			ctxTimeout,
			generated.AuthDeviceMutator{
				ID:           contract.Set[uuid.UUID]{IsSet: true, Value: deviceID},
				UserID:       contract.Set[*int64]{IsSet: true, Value: new(insertedUser.ID)},
				SessionToken: contract.Set[*uuid.UUID]{IsSet: true, Value: &sessionToken},
			},
		)
		require.NoError(t, err)
		assert.Equal(t, deviceID, insertedDev.ID)
		require.NotNil(t, insertedDev.SessionToken)
		assert.Equal(t, sessionToken, *insertedDev.SessionToken)

		devices, err := deviceQuery.
			With(generated.Schema.Auth.Device.User).
			Where(generated.Schema.Auth.Device.ID.Eq(deviceID)).
			Get(ctxTimeout)
		require.NoError(t, err)
		require.Len(t, devices, 1)
		assert.Equal(t, deviceID, devices[0].ID)
		require.NotNil(t, devices[0].SessionToken)
		assert.Equal(t, sessionToken, *devices[0].SessionToken)
		require.NotNil(t, devices[0].User)
		assert.Equal(t, insertedUser.ID, devices[0].User.ID)
	})

	t.Run("Invoke generated stored functions", func(t *testing.T) {
		err := generated.CallAuthTouchUserNoop(ctxTimeout, db, insertedUser.ID)
		require.NoError(t, err)

		count, err := generated.CallAuthCountUserDevices(
			ctxTimeout, db, insertedUser.ID,
		)
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})
}
