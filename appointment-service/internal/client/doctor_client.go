package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ErrDoctorNotFound is returned when the doctor does not exist.
var ErrDoctorNotFound = errors.New("doctor not found")

// ErrDoctorServiceUnavailable is returned when the Doctor Service cannot be reached.
var ErrDoctorServiceUnavailable = errors.New("doctor service is unavailable")

// DoctorClient is the outbound port that the use case depends on.
// Depend on this interface, not on the concrete HTTP client, so it can be mocked in tests.
type DoctorClient interface {
	DoctorExists(doctorID string) error
}

type httpDoctorClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPDoctorClient creates a production HTTP client for the Doctor Service.
// A 5-second timeout is applied so the Appointment Service never hangs indefinitely
// waiting for an unresponsive upstream. In production you would layer retries and
// a circuit breaker on top of this timeout.
func NewHTTPDoctorClient(baseURL string) DoctorClient {
	return &httpDoctorClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// DoctorExists calls GET /doctors/{id} on the Doctor Service.
// Returns nil if the doctor is found, ErrDoctorNotFound if it returns 404,
// or ErrDoctorServiceUnavailable for any network or unexpected error.
func (c *httpDoctorClient) DoctorExists(doctorID string) error {
	url := fmt.Sprintf("%s/doctors/%s", c.baseURL, doctorID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		log.Printf("[appointment-service] failed to reach Doctor Service: %v", err)
		return ErrDoctorServiceUnavailable
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// Drain the body to confirm the doctor resource was returned.
		var body map[string]interface{}
		if jsonErr := json.NewDecoder(resp.Body).Decode(&body); jsonErr != nil {
			log.Printf("[appointment-service] unexpected response from Doctor Service: %v", jsonErr)
			return ErrDoctorServiceUnavailable
		}
		return nil
	case http.StatusNotFound:
		return ErrDoctorNotFound
	default:
		log.Printf("[appointment-service] unexpected status %d from Doctor Service", resp.StatusCode)
		return ErrDoctorServiceUnavailable
	}
}
