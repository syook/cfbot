package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var cloudflareAPIBaseURL = "https://api.cloudflare.com/client/v4"

// legacyOriginCAKeyPrefix is the prefix of the deprecated Origin CA keys (X-Auth-User-Service-Key)
const legacyOriginCAKeyPrefix string = "v1.0-"

var httpClient = &http.Client{Timeout: 60 * time.Second}

// originCACertificateRequest is the body sent to create an Origin CA certificate
// https://developers.cloudflare.com/api/resources/origin_ca_certificates/methods/create/
type originCACertificateRequest struct {
	Hostnames         []string `json:"hostnames"`
	RequestType       string   `json:"request_type"`
	RequestedValidity int      `json:"requested_validity"`
	CSR               string   `json:"csr"`
}

// originCACertificate is the subset of the Origin CA certificate returned by cloudflare that cfbot uses
type originCACertificate struct {
	ID          string `json:"id"`
	Certificate string `json:"certificate"`
}

type cloudflareAPIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cloudflareAPIResponse struct {
	Success bool                 `json:"success"`
	Errors  []cloudflareAPIError `json:"errors"`
	Result  json.RawMessage      `json:"result"`
}

// cloudflareRequest makes an authenticated request to the cloudflare API using the API token
// and decodes the "result" field of the response into result
func cloudflareRequest(method, path, apiToken string, body interface{}, result interface{}) error {
	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		requestBody = bytes.NewReader(payload)
	}

	request, err := http.NewRequest(method, cloudflareAPIBaseURL+path, requestBody)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+apiToken)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("cloudflare API request %s %s failed: %v", method, path, err)
	}
	defer response.Body.Close()

	responseBody, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("failed to read cloudflare API response: %v", err)
	}

	var apiResponse cloudflareAPIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		return fmt.Errorf("cloudflare API %s %s returned HTTP %d with an unexpected body", method, path, response.StatusCode)
	}

	if !apiResponse.Success || response.StatusCode >= 300 {
		messages := make([]string, 0, len(apiResponse.Errors))
		for _, apiError := range apiResponse.Errors {
			messages = append(messages, fmt.Sprintf("%d: %s", apiError.Code, apiError.Message))
		}
		if len(messages) == 0 {
			messages = append(messages, "no error details returned")
		}
		return fmt.Errorf("cloudflare API %s %s failed (HTTP %d): %s", method, path, response.StatusCode, strings.Join(messages, "; "))
	}

	if result == nil {
		return nil
	}
	if err := json.Unmarshal(apiResponse.Result, result); err != nil {
		return fmt.Errorf("failed to decode cloudflare API result: %v", err)
	}
	return nil
}

// createOriginCACertificate creates a new Origin CA certificate for the given CSR
func createOriginCACertificate(apiToken string, certificateRequest originCACertificateRequest) (*originCACertificate, error) {
	var certificate originCACertificate
	if err := cloudflareRequest(http.MethodPost, "/certificates", apiToken, certificateRequest, &certificate); err != nil {
		return nil, err
	}
	if certificate.Certificate == "" || certificate.ID == "" {
		return nil, fmt.Errorf("cloudflare API returned an empty certificate")
	}
	return &certificate, nil
}

// revokeOriginCACertificate revokes the Origin CA certificate with the given id
func revokeOriginCACertificate(apiToken string, certificateID string) error {
	return cloudflareRequest(http.MethodDelete, "/certificates/"+url.PathEscape(certificateID), apiToken, nil, nil)
}
