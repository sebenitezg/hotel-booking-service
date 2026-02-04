package hotel

import (
	// "context"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/sebenitezg/hotel-booking-service/config"
)

const (
	RoomsBasePath  = "/v1/rooms"
	HotelsBasePath = "/v1/hotels"
)

type Client struct {
	baseUrl    string
	httpClient *http.Client
}

func NewHotelServiceClient(clientConf config.HTTPClientConfigurations) *Client {
	return &Client{
		baseUrl: clientConf.ServiceURL,
		httpClient: &http.Client{
			Timeout: time.Duration(int64(clientConf.Timeout)),
		},
	}
}

func (c *Client) GetRoomDetails(ctx context.Context, id uuid.UUID) (Room, error) {
	url := c.baseUrl + RoomsBasePath + id.String()

	// Make the HTTP request
	response, err := httpRequest(c.httpClient, http.MethodGet, url, nil)
	if err != nil {
		return Room{}, fmt.Errorf("Error fetching room details: %v", err)
	}

	// Process the response
	roomDetails, ok := response.(map[string]interface{})
	if !ok {
		return Room{}, fmt.Errorf("Error: Unexpected response format")
	}

	// Map the response to the Room struct
	room := Room{
		ID:          uuid.FromString(roomDetails["id"].(string)),
		HotelID:     uuid.FromString(roomDetails["hotel_id"].(string)),
		Name:        roomDetails["name"].(string),
		Description: roomDetails["description"].(string),
		Capacity:    int(roomDetails["capacity"].(float64)),
		Images:      toStringSlice(roomDetails["images"]),
	}

	return room, nil
}

func httpRequest(client *http.Client, method string, url string, payload any) (any, error) {
	var bodyPayload io.Reader
	if payload != nil {
		bytePayload, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		bodyPayload = bytes.NewBuffer(bytePayload)
	}

	req, err := http.NewRequest(method, url, bodyPayload)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to make request: %s", resp.Status)
	}

	var responseBody any
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		return nil, err
	}

	return responseBody, nil
}
