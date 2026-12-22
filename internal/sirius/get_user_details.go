package sirius

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

type UserDetails struct {
	ID       int      `json:"id"`
	Roles    []string `json:"roles"`
	Username string   `json:"displayName"`
}

func (u UserDetails) IsFinanceManager() bool {
	return slices.Contains(u.Roles, "Finance Manager")
}

func (u UserDetails) IsSystemManager() bool {
	return slices.Contains(u.Roles, "System Admin")
}

func (u UserDetails) IsAllocations() bool {
	return slices.Contains(u.Roles, "Allocate Client")
}

func (u UserDetails) IsPanelDeputyUser() bool {
	for _, role := range u.Roles {
		if role == "Panel Deputy User" {
			return true
		}
	}

	return false
}

func (u UserDetails) GetRoles() string {
	return strings.Join(u.Roles, ",")
}

func (c *Client) GetUserDetails(ctx Context) (UserDetails, error) {
	var v UserDetails

	req, err := c.newRequest(ctx, http.MethodGet, SupervisionAPIPath+"/v1/users/current", nil)
	if err != nil {
		return v, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return v, err
	}
	defer unchecked(resp.Body.Close)

	if resp.StatusCode == http.StatusUnauthorized {
		return v, ErrUnauthorized
	}

	if resp.StatusCode != http.StatusOK {
		return v, newStatusError(resp)
	}

	err = json.NewDecoder(resp.Body).Decode(&v)

	return v, err
}
