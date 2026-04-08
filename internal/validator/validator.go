package validator

import (
	"99team-public-api/internal/api"
	"fmt"
)

var listingTypeMap = map[string]struct{}{
	"rent": {},
	"sale": {},
}

func ValidateQueryParams(pageNum, pageSize string) error {
	if pageNum == "" {
		return fmt.Errorf("missing mandatory parameter page_num")
	}

	if pageSize == "" {
		return fmt.Errorf("missing mandatory parameter page_size")
	}
	return nil
}

func ValidateNameRequest(name string) error {
	if name == "" {
		return fmt.Errorf("missing mandatory parameter name")
	}
	return nil
}

func ValidateCreateListingRequest(request api.NewListingRequest) error {
	if request.UserID == 0 {
		return fmt.Errorf("missing mandatory parameter user_id")
	}
	if request.ListingType == "" {
		return fmt.Errorf("missing mandatory parameter listing_type")
	}

	if _, ok := listingTypeMap[request.ListingType]; !ok {
		return fmt.Errorf("unknown listing_type")
	}

	if request.Price <= 0 {
		return fmt.Errorf("invalid price, must be greater than 0")
	}
	return nil
}
