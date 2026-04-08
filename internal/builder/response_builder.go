package builder

import "99team-public-api/internal/api"

func ListingsResponseBuilder(result bool, usersResponse api.ListUserServiceResponse, listingsResponse api.ListingServiceResponse) api.PublicListingsResponse {
	var listings []api.PublicListingsDataResponse
	if result {
		userIdMap := make(map[int64]api.UserServiceDataResponse)
		for _, user := range usersResponse.Users {
			userIdMap[user.ID] = user
		}

		for _, listing := range listingsResponse.Listing {
			user := userIdMap[listing.UserId]
			listings = append(listings, api.PublicListingsDataResponse{
				Id:          listing.Id,
				ListingType: listing.ListingType,
				Price:       listing.Price,
				CreatedAt:   listing.CreatedAt,
				UpdatedAt:   listing.UpdatedAt,
				User:        user,
			})
		}
	} else {
		listings = []api.PublicListingsDataResponse{}
	}

	return api.PublicListingsResponse{
		Result:   result,
		Listings: listings,
	}
}

func CreateUserResponseBuilder(result bool, user api.CreateUserServiceResponse) api.PublicCreateUserResponse {
	var userResp api.PublicCreateUserResponse

	if result {
		userResp = api.PublicCreateUserResponse{
			User: user.User,
		}
	} else {
		userResp = api.PublicCreateUserResponse{}
	}

	return userResp
}

func CreateListingResponseBuilder(result bool, listing api.ListingServiceDataResponse) api.PublicCreateListingResponse {
	var listingResp api.PublicCreateListingResponse

	if result {
		listingResp = api.PublicCreateListingResponse{
			Listing: listing,
		}
	} else {
		listingResp = api.PublicCreateListingResponse{}
	}
	return listingResp
}
