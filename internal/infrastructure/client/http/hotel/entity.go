package hotel

import "github.com/gofrs/uuid/v5"

type Hotel struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	Rating      float64   `json:"rating"`
	Rooms       []Room    `json:"rooms"`
}

type Room struct {
	ID          uuid.UUID `json:"id"`
	HotelID     uuid.UUID `json:"hotel_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Capacity    int       `json:"capacity"`
	Price       float64   `json:"price"`
	Images      []string  `json:"images"`
}
