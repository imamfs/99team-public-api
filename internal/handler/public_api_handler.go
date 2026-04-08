package handler

import (
	"99team-public-api/config"
	"99team-public-api/internal/api"
	"99team-public-api/internal/builder"
	"99team-public-api/internal/helper"
	"99team-public-api/internal/validator"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type publicApiHandler struct {
	baseUserServiceURL    string
	baseListingServiceURL string
	listingsURL           string
	usersURL              string
}

func NewPublicApiHandler(cfg config.Config) *publicApiHandler {
	return &publicApiHandler{
		baseUserServiceURL:    cfg.BaseUserServiceURL,
		baseListingServiceURL: cfg.BaseListingServiceURL,
		listingsURL:           cfg.ListingsURL,
		usersURL:              cfg.UsersURL,
	}
}

func (h *publicApiHandler) Listings(ctx *gin.Context) {
	pageNum := ctx.Query("page_num")
	pageSize := ctx.Query("page_size")
	userId := ctx.Query("user_id")

	// Validate query parameters
	if err := validator.ValidateQueryParams(pageNum, pageSize); err != nil {
		fmt.Printf("validation error: %v", err)
		ctx.JSON(http.StatusBadRequest, builder.ListingsResponseBuilder(false, api.ListUserServiceResponse{}, api.ListingServiceResponse{}))
		return
	}

	var url string
	if userId != "" {
		url = h.baseListingServiceURL + h.listingsURL + "?page_num=" + pageNum + "&page_size=" + pageSize + "&user_id=" + userId
	} else {
		url = h.baseListingServiceURL + h.listingsURL + "?page_num=" + pageNum + "&page_size=" + pageSize
	}

	// Fetch listings from the listing service
	listingsSvcResp, statusCode, err := helper.SendRequest(ctx, "GET", url, nil)
	if err != nil {
		fmt.Printf("failed send listing request: %v", err)
		ctx.JSON(statusCode, builder.ListingsResponseBuilder(false, api.ListUserServiceResponse{}, api.ListingServiceResponse{}))
		return
	}

	if statusCode != http.StatusOK {
		fmt.Printf("failed listings response: %d", statusCode)
		ctx.JSON(statusCode, builder.ListingsResponseBuilder(false, api.ListUserServiceResponse{}, api.ListingServiceResponse{}))
		return
	}

	var listingsObject api.ListingServiceResponse

	if err := json.Unmarshal(listingsSvcResp, &listingsObject); err != nil {
		fmt.Printf("failed marshal listings response: %v", err)
		ctx.JSON(http.StatusInternalServerError, builder.ListingsResponseBuilder(false, api.ListUserServiceResponse{}, api.ListingServiceResponse{}))
		return
	}

	// Extract unique user IDs from the listings
	var userIds = map[int64]struct{}{}
	for _, value := range listingsObject.Listing {
		userIds[value.UserId] = struct{}{}
	}

	// Convert the user IDs to a slice for the query parameter
	var idSlice []int64
	for key := range userIds {
		idSlice = append(idSlice, key)
	}

	// Build the URL for fetching user details by IDs
	var ids []string
	for _, id := range idSlice {
		ids = append(ids, strconv.FormatInt(id, 10))
	}

	urlGetByIds := h.baseUserServiceURL + h.usersURL + "/list?ids=" + strings.Join(ids, ",")

	// Fetch user details by IDs
	userSvcResp, code, err := helper.SendRequest(ctx, "GET", urlGetByIds, nil)
	if err != nil {
		fmt.Printf("failed request user data: %v\n", err)
		ctx.JSON(code, builder.ListingsResponseBuilder(false, api.ListUserServiceResponse{}, api.ListingServiceResponse{}))
		return
	}

	var usersObj api.ListUserServiceResponse

	// Check if the response status code is not OK
	if err := json.Unmarshal(userSvcResp, &usersObj); err != nil {
		fmt.Printf("failed marshal user response: %v", err)
		ctx.JSON(http.StatusInternalServerError, builder.ListingsResponseBuilder(false, api.ListUserServiceResponse{}, api.ListingServiceResponse{}))
		return
	}

	ctx.JSON(http.StatusOK, builder.ListingsResponseBuilder(true, usersObj, listingsObject))
}

func (h *publicApiHandler) CreateUser(ctx *gin.Context) {
	var req api.UserRequest

	// Decode the request body into the UserRequest struct
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		fmt.Printf("failed decode request body: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	// Validate the user name in the request
	if err := validator.ValidateNameRequest(req.Name); err != nil {
		fmt.Printf("failed validate user name: %v\n", err)
		ctx.JSON(http.StatusBadRequest, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	// Build the URL with the user name as a query parameter
	nameParam := url.Values{}
	nameParam.Add("name", req.Name)

	url := h.baseUserServiceURL + h.usersURL + "?" + nameParam.Encode()
	resp, statusCode, err := helper.SendRequest(ctx, "POST", url, nil)
	if err != nil {
		fmt.Printf("failed request new user: %v\n", err)
		ctx.JSON(statusCode, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	// Check if the response status code is not OK
	if statusCode != http.StatusOK {
		fmt.Printf("failed request new user, with http status: %d, error %v\n", statusCode, err)
		ctx.JSON(statusCode, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	// Unmarshal the response from the user service into the CreateUserServiceResponse struct
	var createUserResp api.CreateUserServiceResponse
	if err := json.Unmarshal(resp, &createUserResp); err != nil {
		fmt.Printf("failed marshal create user response: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	ctx.JSON(http.StatusOK, builder.CreateUserResponseBuilder(true, createUserResp))
}

func (h *publicApiHandler) CreateListing(ctx *gin.Context) {
	var req api.NewListingRequest

	// Decode the request body into the NewListingRequest struct
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		fmt.Printf("failed decode new listing body: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	// Validate the new listing request
	if err := validator.ValidateCreateListingRequest(req); err != nil {
		fmt.Printf("failed to validate new listing request: %v\n", err)
		ctx.JSON(http.StatusBadRequest, builder.CreateUserResponseBuilder(false, api.CreateUserServiceResponse{}))
		return
	}

	// Build the URL with the listing details as query parameters
	url := h.baseListingServiceURL + h.listingsURL + "?user_id=" + strconv.FormatInt(req.UserID, 10) + "&listing_type=" + req.ListingType + "&price=" + strconv.FormatInt(req.Price, 10)
	resp, statusCode, err := helper.SendRequest(ctx, "POST", url, nil)
	if err != nil {
		fmt.Printf("failed request new listing: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, builder.CreateListingResponseBuilder(false, api.ListingServiceDataResponse{}))
		return
	}

	// Check if the response status code is not OK
	if statusCode != http.StatusOK {
		fmt.Printf("failed request new listing, with http status: %d\n", statusCode)
		ctx.JSON(statusCode, builder.CreateListingResponseBuilder(false, api.ListingServiceDataResponse{}))
		return
	}

	// Unmarshal the response from the listing service into the PublicCreateListingResponse struct
	var createListResp api.PublicCreateListingResponse
	if err := json.Unmarshal(resp, &createListResp); err != nil {
		fmt.Printf("failed marshal create listing response: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, builder.CreateListingResponseBuilder(false, api.ListingServiceDataResponse{}))
		return
	}

	ctx.JSON(http.StatusOK, builder.CreateListingResponseBuilder(true, createListResp.Listing))
}
