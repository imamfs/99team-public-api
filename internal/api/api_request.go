package api

type UserRequest struct {
	Name string `json:"name"`
}

type NewListingRequest struct {
	UserID      int64  `json:"user_id"`
	ListingType string `json:"listing_type"`
	Price       int64  `json:"price"`
}
