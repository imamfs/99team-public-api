package api

type ListingServiceDataResponse struct {
	Id          int64  `json:"id"`
	UserId      int64  `json:"user_id"`
	ListingType string `json:"listing_type"`
	Price       int64  `json:"price"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

type ListingServiceResponse struct {
	Result  bool                         `json:"result"`
	Listing []ListingServiceDataResponse `json:"listings"`
}

type CreateListingServiceResponse struct {
	Result  bool                         `json:"result"`
	Listing []ListingServiceDataResponse `json:"listing_id"`
}

type UserServiceDataResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type ListUserServiceResponse struct {
	Result bool                      `json:"result"`
	Users  []UserServiceDataResponse `json:"users"`
}

type UserServiceByIdResponse struct {
	Result bool                    `json:"result"`
	User   UserServiceDataResponse `json:"user"`
}

type CreateUserServiceResponse struct {
	Result bool                    `json:"result"`
	User   UserServiceDataResponse `json:"user"`
}

type PublicListingsDataResponse struct {
	Id          int64                   `json:"id"`
	ListingType string                  `json:"listing_type"`
	Price       int64                   `json:"price"`
	CreatedAt   int64                   `json:"created_at"`
	UpdatedAt   int64                   `json:"updated_at"`
	User        UserServiceDataResponse `json:"user"`
}

type PublicListingsResponse struct {
	Result   bool                         `json:"result"`
	Listings []PublicListingsDataResponse `json:"listings"`
}

type PublicCreateUserResponse struct {
	User UserServiceDataResponse `json:"user"`
}

type PublicCreateListingResponse struct {
	Listing ListingServiceDataResponse `json:"listing"`
}
