package users_test

import (
	"net/http"
	"testing"

	"github.com/KochKevin/effective-spoon-v2/internal/testutil/testenv"
	userssapi "github.com/KochKevin/effective-spoon-v2/internal/users/generated"
	usersclient "github.com/KochKevin/effective-spoon-v2/internal/users/generated/client"
	"github.com/stretchr/testify/require"
)

func Test_GetAllUsers(t *testing.T) {

	t.Parallel()

	env := testenv.New(t)

	c, err := usersclient.NewClientWithResponses(env.URL + "/api/")
	require.NoError(t, err, "no error when creating client")

	//Create 2 Users. Admin and User. Login with Admin
	env.Login(t, userssapi.UserRoleAdmin)
	require.NoError(t, err)
	_, err = env.SeedUser(t, userssapi.UserRoleUser)
	require.NoError(t, err)

	//Get Users
	res, err := c.GetUsersWithResponse(t.Context())
	require.NoError(t, err)

	//Check return value
	require.Equal(t, http.StatusOK, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")

	// Before we are able to check the length. The db migrations need to be free of any inserts of users
	//require.Len(t, res.JSON200, 2, "should only return two users")

}

func Test_GetAllUsers_Forbidden(t *testing.T) {

	t.Parallel()

	env := testenv.New(t)

	c, err := usersclient.NewClientWithResponses(env.URL + "/api/")
	require.NoError(t, err, "no error when creating client")

	//Create 2 Users. Two Users. Login with Admin
	env.Login(t, userssapi.UserRoleUser)
	_, err = env.SeedUser(t, userssapi.UserRoleUser)
	require.NoError(t, err)

	//Get Users
	res, err := c.GetUsersWithResponse(t.Context())
	require.NoError(t, err)

	//Check return value
	require.Equal(t, http.StatusForbidden, res.StatusCode(), "has wrong status code")
}

func Test_GetAllUsers_Unauthorized(t *testing.T) {

	t.Parallel()

	env := testenv.New(t)

	c, err := usersclient.NewClientWithResponses(env.URL + "/api/")
	require.NoError(t, err, "no error when creating client")

	//Create 2 Users. Two Users. Dont Login
	env.Login(t, userssapi.UserRoleUser)
	_, err = env.SeedUser(t, userssapi.UserRoleUser)
	require.NoError(t, err)

	//Get Users
	res, err := c.GetUsersWithResponse(t.Context())
	require.NoError(t, err)

	//Check return value
	require.Equal(t, http.StatusUnauthorized, res.StatusCode(), "has wrong status code")
}
