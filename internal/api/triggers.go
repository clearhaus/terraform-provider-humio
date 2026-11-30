package api

import "errors"

// Shared by the newer trigger types (filter and aggregate alerts).

// ErrNotFound is returned when a looked up entity does not exist.
var ErrNotFound = errors.New("not found")

// queryOwnership is the queryOwnership field shared by the newer alert types.
type queryOwnership struct {
	Typename string `json:"__typename"`
	ID       string `json:"id"`
}

// ownershipTypeAndUser translates the query ownership into the values used
// when creating or updating an alert. Only user ownership names a user.
func (o queryOwnership) ownershipTypeAndUser() (string, string) {
	if o.Typename == "UserOwnership" {
		return "User", o.ID
	}
	return "Organization", ""
}

// addRunAsUser sets the user an alert runs as. The user only applies to user
// ownership, and a caller may still hold one after switching to organization
// ownership, so it is left out then. Without it, Humio uses the calling user.
func addRunAsUser(variables map[string]interface{}, ownershipType, userID string) {
	if ownershipType == "User" && userID != "" {
		variables["RunAsUserID"] = userID
	}
}

type actionReference struct {
	ID string `json:"id"`
}

func actionIDs(actions []actionReference) []string {
	ids := make([]string, len(actions))
	for i, action := range actions {
		ids[i] = action.ID
	}
	return ids
}

// nonNil returns s, or an empty slice if s is nil. Several list inputs are
// non-nullable in the GraphQL schema.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
