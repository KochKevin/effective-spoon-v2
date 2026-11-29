package shoppingcarts_test

import (
	"fmt"
	"net/http"
	"testing"
	"uuid"

	"github.com/KochKevin/effective-spoon-v2/internal/products"
	"github.com/KochKevin/effective-spoon-v2/internal/shoppingcarts"
	shoppingcartsclient "github.com/KochKevin/effective-spoon-v2/internal/shoppingcarts/generated/client"
	"github.com/KochKevin/effective-spoon-v2/internal/testutil/testenv"
	"github.com/KochKevin/effective-spoon-v2/internal/users"
	"github.com/stretchr/testify/require"
)

const module = "shoppingcart"

func Test_CreateEmptyCart(t *testing.T) {

	t.Parallel()

	env := testenv.New(t)

	c := requireClient(t, env)

	user := login(t, env)

	//Create Cart
	res, err := c.PostShoppingCartsCurrentWithResponse(t.Context())
	require.NoError(t, err, "no error at posting shopping cart")

	//Check return value
	require.Equal(t, http.StatusCreated, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")

	require.Equal(t, string(shoppingcarts.ShoppingCartActive), res.JSON201.Status, "cart should have correct status")
	require.Empty(t, res.JSON201.LineItems, "there shouldn't be any line items")
	require.Zero(t, res.JSON201.FullPrice, "the price should be zero")

	require.False(t, res.JSON201.UseEvent, "cart shouldn't use an event")
	require.Equal(t, user.Id.String(), res.JSON201.UserId, "cart must have the same user id as the user who created it")

}

func Test_CreateCartAndAddProduct(t *testing.T) {
	t.Parallel()
	env := testenv.New(t)
	c := requireClient(t, env)
	user := login(t, env)
	//Create Cart
	_, err := c.PostShoppingCartsCurrentWithResponse(t.Context())
	require.NoError(t, err, "no error at posting shopping cart")

	//Create Product
	p, err := env.SeedProduct(t)
	require.NoError(t, err, "no error at seeding a product")
	//Add Product
	res := addProduct(t, c, p)

	//Check return value
	require.Equal(t, http.StatusOK, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")
	require.Equal(t, string(shoppingcarts.ShoppingCartActive), res.JSON200.Status, "cart should have correct status")
	require.NotEmpty(t, res.JSON200.LineItems, "line items should be not empty")

	require.Len(t, res.JSON200.LineItems, 1, "only one line item")
	requireLineItem(t, res.JSON200.LineItems[0], p, 1)

	require.False(t, res.JSON200.UseEvent, "cart shouldn't use an event")
	require.Equal(t, user.Id.String(), res.JSON200.UserId, "cart must have the same user id as the user who created it")

}

func Test_RemoveProductFromCartWithOneProduct(t *testing.T) {

	t.Parallel()
	env := testenv.New(t)
	c := requireClient(t, env)
	user := login(t, env)
	//Create Cart
	_, err := c.PostShoppingCartsCurrentWithResponse(t.Context())
	require.NoError(t, err, "no error at posting shopping cart")

	//Create Product
	p, err := env.SeedProduct(t)
	require.NoError(t, err, "no error at seeding a product")
	//Add Product
	addProduct(t, c, p)

	//Remove Product
	res := removeProduct(t, c, p)

	//Check return value

	require.Equal(t, http.StatusOK, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")

	require.Empty(t, res.JSON200.LineItems, "line items should be empty")
	require.Zero(t, res.JSON200.FullPrice, "the price should be zero")
	require.False(t, res.JSON200.UseEvent, "cart shouldn't use an event")

	requireCart(t, res.JSON200, shoppingcarts.ShoppingCartActive, uuid.UUID(user.Id), false)

}

func Test_RemoveProductFromEmptyCart(t *testing.T) {

	t.Parallel()
	env := testenv.New(t)
	c := requireClient(t, env)
	user := login(t, env)

	//Create Cart
	_, err := c.PostShoppingCartsCurrentWithResponse(t.Context())
	require.NoError(t, err, "no error at posting shopping cart")

	//Create Product
	p, err := env.SeedProduct(t)
	require.NoError(t, err, "no error at seeding a product")

	//Remove Product
	res := removeProduct(t, c, p)

	//Check return value
	require.Equal(t, http.StatusOK, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")
	require.Empty(t, res.JSON200.LineItems, "line items should be empty")

	require.Empty(t, res.JSON200.LineItems, "there shouldn't be any line items")
	require.Zero(t, res.JSON200.FullPrice, "the price should be zero")

	require.False(t, res.JSON200.UseEvent, "cart shouldn't use an event")

	requireCart(t, res.JSON200, shoppingcarts.ShoppingCartActive, uuid.UUID(user.Id), false)

}

func Test_AddProductDuplicates(t *testing.T) {

	t.Parallel()
	env := testenv.New(t)
	c := requireClient(t, env)
	user := login(t, env)

	//Create Cart
	_, err := c.PostShoppingCartsCurrentWithResponse(t.Context())
	require.NoError(t, err, "no error at posting shopping cart")

	//Create Product
	p, err := env.SeedProduct(t)
	require.NoError(t, err, "no error at seeding a product")

	//Add Product
	addProduct(t, c, p)

	//Add Product
	res := addProduct(t, c, p)

	//Check return value
	require.Equal(t, http.StatusOK, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")
	require.NotEmpty(t, res.JSON200.LineItems, "line items should be not empty")

	require.Len(t, res.JSON200.LineItems, 1, "only one line item")
	requireLineItem(t, res.JSON200.LineItems[0], p, 2)

	require.Equal(t, 2*p.Price.GetAsEuro(), res.JSON200.FullPrice, "full price should be only one product price")

	require.False(t, res.JSON200.UseEvent, "cart shouldn't use an event")

	requireCart(t, res.JSON200, shoppingcarts.ShoppingCartActive, uuid.UUID(user.Id), false)

}

func Test_AddMultipleDifferentKindOfProducts(t *testing.T) {

	t.Parallel()
	env := testenv.New(t)
	c := requireClient(t, env)
	user := login(t, env)

	//Create Cart
	_, err := c.PostShoppingCartsCurrentWithResponse(t.Context())
	require.NoError(t, err, "no error at posting shopping cart")

	//Create Product
	p1, err := env.SeedProduct(t)
	require.NoError(t, err, "no error at seeding a product")

	//Create Product
	p2, err := env.SeedProduct(t)
	require.NoError(t, err, "no error at seeding a product")

	//Add Product
	addProduct(t, c, p1)

	//Add Product
	res := addProduct(t, c, p2)

	//Check return value
	require.Equal(t, http.StatusOK, res.StatusCode(), "has wrong status code")
	require.NotNil(t, res.Body, "response body is not nil")
	require.NotEmpty(t, res.JSON200.LineItems, "line items should be not empty")

	require.Len(t, res.JSON200.LineItems, 2, "two line items")

	//P1
	requireLineItem(t, res.JSON200.LineItems[0], p1, 1)

	//P2
	requireLineItem(t, res.JSON200.LineItems[1], p2, 1)

	require.Equal(t,
		p1.Price.GetAsEuro()+p2.Price.GetAsEuro(),
		res.JSON200.FullPrice,
		"full price should be only one product price")

	require.False(t, res.JSON200.UseEvent, "cart shouldn't use an event")

	requireCart(t, res.JSON200, shoppingcarts.ShoppingCartActive, uuid.UUID(user.Id), false)

}


func requireLineItem(t *testing.T, l shoppingcartsclient.LineItem, p products.Product, productAmount int) {
	require.Equal(t, p.Id.String(), l.ProductId, "should be the correct product id")
	require.Equal(t, productAmount, l.Amount, fmt.Sprint("should have an amount of ", productAmount))
	require.Equal(t, p.Name, l.ProductName, "should be same name")
	require.Equal(t, float32(productAmount)*p.Price.GetAsEuro(), l.Price, "should be same price")
}

func requireCart(t *testing.T, s *shoppingcartsclient.ShoppingCart, status shoppingcarts.ShoppingCartStatus, creatorId uuid.UUID, usesEvent bool) {
	require.Equal(t, string(status), s.Status, "cart has wrong status")
	require.Equal(t, creatorId.String(), s.UserId, "cart must have the same user id as the user who created it")
	require.Equal(t, usesEvent, s.UseEvent)
	if usesEvent {
		require.NotNil(t, s.EventUsage)
	}
}

func requireClient(t *testing.T, env *testenv.Env) *shoppingcartsclient.ClientWithResponses {
	c, err := shoppingcartsclient.NewClientWithResponses(env.URL + "/api/")
	require.NoError(t, err, "no error when creating client")
	return c
}

func addProduct(t *testing.T, c *shoppingcartsclient.ClientWithResponses, p products.Product) *shoppingcartsclient.PostShoppingCartsCurrentIncreaseResponse {
	resp, err := c.PostShoppingCartsCurrentIncreaseWithResponse(
		t.Context(),
		&shoppingcartsclient.PostShoppingCartsCurrentIncreaseParams{
			ProductID: p.Id.String(),
		},
	)
	require.NoError(t, err, "no error at adding product to shopping cart")
	return resp
}

func removeProduct(t *testing.T, c *shoppingcartsclient.ClientWithResponses, p products.Product) *shoppingcartsclient.PostShoppingCartsCurrentDecreaseResponse {
	resp, err := c.PostShoppingCartsCurrentDecreaseWithResponse(
		t.Context(),
		&shoppingcartsclient.PostShoppingCartsCurrentDecreaseParams{
			ProductID: p.Id.String(),
		},
	)
	require.NoError(t, err, "no error at removing product from shopping cart")
	return resp
}

func login(t *testing.T, env *testenv.Env) users.User {
	//Create User
	user, err := env.SeedUser(t)
	require.NoError(t, err, "no error seeding a user")

	//Login User
	err = env.App.Services.Input.EnterRfid(t.Context(), string(user.Code))
	require.NoError(t, err, "no error at login")

	return user
}
