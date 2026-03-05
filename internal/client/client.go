package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const apiPathPrefix = "/api/v1"

// Client is the Profilarr API client.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// New creates a new Profilarr API client.
func New(baseURL, apiKey string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base_url: %w", err)
	}
	base := strings.TrimSuffix(u.String(), "/")

	return &Client{
		baseURL:    base,
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}, nil
}

// apiURL returns the full URL for an API path (path should start with /).
func (c *Client) apiURL(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return c.baseURL + apiPathPrefix + path
}

// do performs an HTTP request with X-Api-Key auth.
func (c *Client) do(method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.apiURL(path), bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// ErrorResponse is the API error envelope.
type ErrorResponse struct {
	Error string `json:"error"`
}

// parseError reads an error response body.
func parseError(resp *http.Response) string {
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return resp.Status
	}
	var er ErrorResponse
	if json.Unmarshal(body, &er) == nil && er.Error != "" {
		return er.Error
	}
	return string(body)
}

// ArrInstanceResponse matches the API ArrInstanceResponse (apiKey redacted).
type ArrInstanceResponse struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	URL       string   `json:"url"`
	Tags      []string `json:"tags"`
	Enabled   bool     `json:"enabled"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// ArrInstancesListResponse is the list response envelope.
type ArrInstancesListResponse struct {
	Instances []ArrInstanceResponse `json:"instances"`
}

// ArrInstanceCreateRequest is the create request body.
type ArrInstanceCreateRequest struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	URL     string   `json:"url"`
	APIKey  string   `json:"apiKey"`
	Tags    []string `json:"tags,omitempty"`
	Enabled *bool    `json:"enabled,omitempty"`
}

// ArrInstanceCreateResponse is the create response envelope.
type ArrInstanceCreateResponse struct {
	Instance ArrInstanceResponse `json:"instance"`
}

// ArrInstanceGetResponse is the get response envelope.
type ArrInstanceGetResponse struct {
	Instance ArrInstanceResponse `json:"instance"`
}

// ArrInstancePatchRequest is the partial update body.
type ArrInstancePatchRequest struct {
	Name    *string  `json:"name,omitempty"`
	Type    *string  `json:"type,omitempty"`
	URL     *string  `json:"url,omitempty"`
	APIKey  *string  `json:"apiKey,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Enabled *bool    `json:"enabled,omitempty"`
}

// ArrInstanceUpdateResponse is the update response envelope.
type ArrInstanceUpdateResponse struct {
	Instance ArrInstanceResponse `json:"instance"`
}

// ListArrInstances returns all Arr instances.
func (c *Client) ListArrInstances() ([]ArrInstanceResponse, error) {
	resp, err := c.do(http.MethodGet, "/arr/instances", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("list arr instances: %s - %s", resp.Status, parseError(resp))
	}

	var out ArrInstancesListResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode list response: %w", err)
	}
	return out.Instances, nil
}

// GetArrInstance returns a single Arr instance by ID.
func (c *Client) GetArrInstance(id int) (*ArrInstanceResponse, error) {
	resp, err := c.do(http.MethodGet, fmt.Sprintf("/arr/instances/%d", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get arr instance %d: %s - %s", id, resp.Status, parseError(resp))
	}

	var out ArrInstanceGetResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode get response: %w", err)
	}
	return &out.Instance, nil
}

// CreateArrInstance creates a new Arr instance.
func (c *Client) CreateArrInstance(req ArrInstanceCreateRequest) (*ArrInstanceResponse, error) {
	resp, err := c.do(http.MethodPost, "/arr/instances", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("create arr instance: %s - %s", resp.Status, parseError(resp))
	}

	var out ArrInstanceCreateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode create response: %w", err)
	}
	return &out.Instance, nil
}

// UpdateArrInstance partially updates an Arr instance.
func (c *Client) UpdateArrInstance(id int, req ArrInstancePatchRequest) (*ArrInstanceResponse, error) {
	resp, err := c.do(http.MethodPatch, fmt.Sprintf("/arr/instances/%d", id), req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update arr instance %d: %s - %s", id, resp.Status, parseError(resp))
	}

	var out ArrInstanceUpdateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode update response: %w", err)
	}
	return &out.Instance, nil
}

// DeleteArrInstance deletes an Arr instance.
func (c *Client) DeleteArrInstance(id int) error {
	resp, err := c.do(http.MethodDelete, fmt.Sprintf("/arr/instances/%d", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("delete arr instance %d: %s - %s", id, resp.Status, parseError(resp))
	}
	return nil
}

// InstanceSyncSuccessResponse is the response from triggering an instance sync.
type InstanceSyncSuccessResponse struct {
	Success         bool `json:"success"`
	QualityProfiles *struct {
		ItemsSynced int `json:"itemsSynced"`
	} `json:"qualityProfiles,omitempty"`
	DelayProfiles *struct {
		ItemsSynced int `json:"itemsSynced"`
	} `json:"delayProfiles,omitempty"`
	MediaManagement *struct {
		ItemsSynced int `json:"itemsSynced"`
	} `json:"mediaManagement,omitempty"`
}

// TriggerArrInstanceSync triggers a full inline sync for the Arr instance.
func (c *Client) TriggerArrInstanceSync(instanceID int) (*InstanceSyncSuccessResponse, error) {
	resp, err := c.do(http.MethodPost, fmt.Sprintf("/arr/instances/%d/sync", instanceID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		return nil, fmt.Errorf("sync already in progress: %s", parseError(resp))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("trigger sync for instance %d: %s - %s", instanceID, resp.Status, parseError(resp))
	}

	var out InstanceSyncSuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode sync response: %w", err)
	}
	return &out, nil
}

// ---------------------------------------------------------------------------
// ARR Catalogs (read-only)
// ---------------------------------------------------------------------------

// CatalogDatabaseItem is a database with its catalog items.
type CatalogDatabaseItem struct {
	DatabaseID   int               `json:"databaseId"`
	DatabaseName string            `json:"databaseName"`
	Items        []CatalogItemName `json:"items"`
}

// CatalogItemName has a single name field.
type CatalogItemName struct {
	Name string `json:"name"`
}

// CatalogResponse is the shared catalog response shape.
type CatalogResponse struct {
	Databases []CatalogDatabaseItem `json:"databases"`
}

// GetQualityProfilesCatalog returns quality profiles from all PCD databases.
func (c *Client) GetQualityProfilesCatalog() (*CatalogResponse, error) {
	return c.getCatalog("/arr/catalogs/quality-profiles", "")
}

// GetDelayProfilesCatalog returns delay profiles from all PCD databases.
func (c *Client) GetDelayProfilesCatalog() (*CatalogResponse, error) {
	return c.getCatalog("/arr/catalogs/delay-profiles", "")
}

// GetNamingConfigsCatalog returns naming configs. arrType is optional (radarr, sonarr).
func (c *Client) GetNamingConfigsCatalog(arrType string) (*CatalogResponse, error) {
	return c.getCatalog("/arr/catalogs/naming-configs", arrType)
}

// GetMediaSettingsCatalog returns media settings configs. arrType is optional (radarr, sonarr).
func (c *Client) GetMediaSettingsCatalog(arrType string) (*CatalogResponse, error) {
	return c.getCatalog("/arr/catalogs/media-settings", arrType)
}

// GetQualityDefinitionsCatalog returns quality definitions configs. arrType is optional (radarr, sonarr).
func (c *Client) GetQualityDefinitionsCatalog(arrType string) (*CatalogResponse, error) {
	return c.getCatalog("/arr/catalogs/quality-definitions", arrType)
}

func (c *Client) getCatalog(path, arrType string) (*CatalogResponse, error) {
	if arrType != "" {
		path = path + "?arrType=" + url.QueryEscape(arrType)
	}
	resp, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get catalog %s: %s - %s", path, resp.Status, parseError(resp))
	}

	var out CatalogResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode catalog response: %w", err)
	}
	return &out, nil
}

// ---------------------------------------------------------------------------
// ARR Associations (read/write)
// ---------------------------------------------------------------------------

// ProfileSelectionItem is a quality profile selection.
type ProfileSelectionItem struct {
	DatabaseID  int    `json:"databaseId"`
	ProfileName string `json:"profileName"`
}

// QualityProfilesAssociationResponse is the quality profiles association response.
type QualityProfilesAssociationResponse struct {
	Selections []ProfileSelectionItem `json:"selections"`
}

// QualityProfilesAssociationPutRequest is the PUT request body.
type QualityProfilesAssociationPutRequest struct {
	Selections []ProfileSelectionItem `json:"selections"`
}

// SingleConfigAssociation is databaseId + configName (or profileName for delay).
type SingleConfigAssociation struct {
	DatabaseID  *int    `json:"databaseId,omitempty"`
	ConfigName  *string `json:"configName,omitempty"`
	ProfileName *string `json:"profileName,omitempty"`
}

// DelayProfileAssociationResponse uses profileName.
type DelayProfileAssociationResponse struct {
	DatabaseID  *int    `json:"databaseId,omitempty"`
	ProfileName *string `json:"profileName,omitempty"`
}

// GetQualityProfilesAssociation returns quality profiles for an instance.
func (c *Client) GetQualityProfilesAssociation(instanceID int) (*QualityProfilesAssociationResponse, error) {
	var out QualityProfilesAssociationResponse
	if err := c.getAssociation(instanceID, "quality-profiles", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutQualityProfilesAssociation sets quality profiles for an instance.
func (c *Client) PutQualityProfilesAssociation(instanceID int, req QualityProfilesAssociationPutRequest) (*QualityProfilesAssociationResponse, error) {
	var out QualityProfilesAssociationResponse
	if err := c.putAssociation(instanceID, "quality-profiles", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDelayProfileAssociation returns the delay profile for an instance.
func (c *Client) GetDelayProfileAssociation(instanceID int) (*DelayProfileAssociationResponse, error) {
	var out DelayProfileAssociationResponse
	if err := c.getAssociation(instanceID, "delay-profile", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutDelayProfileAssociation sets the delay profile for an instance.
func (c *Client) PutDelayProfileAssociation(instanceID int, databaseID *int, profileName *string) (*DelayProfileAssociationResponse, error) {
	body := map[string]interface{}{}
	if databaseID != nil {
		body["databaseId"] = *databaseID
	} else {
		body["databaseId"] = nil
	}
	if profileName != nil {
		body["profileName"] = *profileName
	} else {
		body["profileName"] = nil
	}
	var out DelayProfileAssociationResponse
	if err := c.putAssociation(instanceID, "delay-profile", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetNamingConfigAssociation returns the naming config for an instance.
func (c *Client) GetNamingConfigAssociation(instanceID int) (*SingleConfigAssociation, error) {
	var out SingleConfigAssociation
	if err := c.getAssociation(instanceID, "naming-config", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutNamingConfigAssociation sets the naming config for an instance.
func (c *Client) PutNamingConfigAssociation(instanceID int, databaseID *int, configName *string) (*SingleConfigAssociation, error) {
	body := map[string]interface{}{}
	if databaseID != nil {
		body["databaseId"] = *databaseID
	} else {
		body["databaseId"] = nil
	}
	if configName != nil {
		body["configName"] = *configName
	} else {
		body["configName"] = nil
	}
	var out SingleConfigAssociation
	if err := c.putAssociation(instanceID, "naming-config", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMediaSettingsAssociation returns the media settings for an instance.
func (c *Client) GetMediaSettingsAssociation(instanceID int) (*SingleConfigAssociation, error) {
	var out SingleConfigAssociation
	if err := c.getAssociation(instanceID, "media-settings", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutMediaSettingsAssociation sets the media settings for an instance.
func (c *Client) PutMediaSettingsAssociation(instanceID int, databaseID *int, configName *string) (*SingleConfigAssociation, error) {
	body := map[string]interface{}{}
	if databaseID != nil {
		body["databaseId"] = *databaseID
	} else {
		body["databaseId"] = nil
	}
	if configName != nil {
		body["configName"] = *configName
	} else {
		body["configName"] = nil
	}
	var out SingleConfigAssociation
	if err := c.putAssociation(instanceID, "media-settings", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetQualityDefinitionsAssociation returns the quality definitions for an instance.
func (c *Client) GetQualityDefinitionsAssociation(instanceID int) (*SingleConfigAssociation, error) {
	var out SingleConfigAssociation
	if err := c.getAssociation(instanceID, "quality-definitions", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutQualityDefinitionsAssociation sets the quality definitions for an instance.
func (c *Client) PutQualityDefinitionsAssociation(instanceID int, databaseID *int, configName *string) (*SingleConfigAssociation, error) {
	body := map[string]interface{}{}
	if databaseID != nil {
		body["databaseId"] = *databaseID
	} else {
		body["databaseId"] = nil
	}
	if configName != nil {
		body["configName"] = *configName
	} else {
		body["configName"] = nil
	}
	var out SingleConfigAssociation
	if err := c.putAssociation(instanceID, "quality-definitions", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) getAssociation(instanceID int, assocType string, out interface{}) error {
	path := fmt.Sprintf("/arr/instances/%d/associations/%s", instanceID, assocType)
	resp, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("get association %s for instance %d: %s - %s", assocType, instanceID, resp.Status, parseError(resp))
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode association response: %w", err)
	}
	return nil
}

func (c *Client) putAssociation(instanceID int, assocType string, body interface{}, out interface{}) error {
	path := fmt.Sprintf("/arr/instances/%d/associations/%s", instanceID, assocType)
	resp, err := c.do(http.MethodPut, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("put association %s for instance %d: %s - %s", assocType, instanceID, resp.Status, parseError(resp))
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode association response: %w", err)
	}
	return nil
}
