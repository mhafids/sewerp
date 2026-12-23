package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type TokensResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token,omitempty"`
	TokenType        string `json:"token_type"`
	ExpiresInSeconds int64  `json:"expires_in_seconds"`
}

type AuthResponse struct {
	Tokens TokensResponse `json:"tokens"`
	User   UserResponse   `json:"user"`
}

type RefreshResponse struct {
	Tokens TokensResponse `json:"tokens"`
	User   UserResponse   `json:"user"`
}

type RoleSummaryResponse struct {
	ID      string `json:"id"`
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	IsOwner bool   `json:"is_owner"`
}

type UserResponse struct {
	ID          string                `json:"id"`
	Email       string                `json:"email"`
	FullName    string                `json:"full_name"`
	AvatarURL   string                `json:"avatar_url"`
	Status      string                `json:"status"`
	IsOwner     bool                  `json:"is_owner"`
	Roles       []RoleSummaryResponse `json:"roles"`
	Permissions []string              `json:"permissions"`
	CreatedAt   time.Time             `json:"created_at"`
}

type MeResponse struct {
	User UserResponse `json:"user"`
}

type PermissionResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Kind        string `json:"kind"`
}

type RoleResponse struct {
	ID          string               `json:"id"`
	Slug        string               `json:"slug"`
	Name        string               `json:"name"`
	Description string               `json:"description,omitempty"`
	IsOwner     bool                 `json:"is_owner"`
	IsSystem    bool                 `json:"is_system"`
	Permissions []PermissionResponse `json:"permissions"`
	CreatedAt   time.Time            `json:"created_at"`
}

type MenuSectionResponse struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Title     string `json:"title"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

type MenuActionResponse struct {
	ID         string `json:"id"`
	Key        string `json:"key"`
	Label      string `json:"label"`
	SortOrder  int    `json:"sort_order"`
	Permission string `json:"permission"`
}

type MenuResponse struct {
	ID           string               `json:"id"`
	SectionID    string               `json:"section_id"`
	Key          string               `json:"key"`
	Label        string               `json:"label"`
	MobileLabel  string               `json:"mobile_label,omitempty"`
	Href         string               `json:"href"`
	Icon         string               `json:"icon,omitempty"`
	SortOrder    int                  `json:"sort_order"`
	IsActive     bool                 `json:"is_active"`
	PermissionID string               `json:"permission_id,omitempty"`
	Actions      []MenuActionResponse `json:"actions"`
}

// Navigation uses camelCase so it can be consumed directly by the SolidJS
// sidebar resolver (SidebarNavConfigObject).
type NavigationActionResponse struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Permission string `json:"permission"`
}

type NavigationItemResponse struct {
	ID          string                     `json:"id"`
	Label       string                     `json:"label"`
	MobileLabel string                     `json:"mobileLabel,omitempty"`
	Href        string                     `json:"href"`
	Icon        string                     `json:"icon,omitempty"`
	End         bool                       `json:"end,omitempty"`
	Actions     []NavigationActionResponse `json:"actions,omitempty"`
}

type NavigationSectionResponse struct {
	ID    string                   `json:"id"`
	Title string                   `json:"title,omitempty"`
	Items []NavigationItemResponse `json:"items"`
}

type NavigationResponse struct {
	BrandTitle       string                      `json:"brandTitle"`
	MobileBrandTitle string                      `json:"mobileBrandTitle"`
	Sections         []NavigationSectionResponse `json:"sections"`
}

type UserListResponse struct {
	Data []UserResponse             `json:"data"`
	Meta sharedmodel.PaginationMeta `json:"meta"`
}

type Connector struct{}

func NewConnector() Connector { return Connector{} }

func (Connector) ToUserResponse(u entities.User) UserResponse {
	roles := make([]RoleSummaryResponse, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, RoleSummaryResponse{ID: r.ID.String(), Slug: r.Slug, Name: r.Name, IsOwner: r.IsOwner})
	}
	perms := make([]string, len(u.Permissions))
	copy(perms, u.Permissions)
	return UserResponse{
		ID: u.ID.String(), Email: u.Email, FullName: u.FullName, AvatarURL: u.AvatarURL,
		Status: string(u.Status), IsOwner: u.IsOwner, Roles: roles, Permissions: perms,
		CreatedAt: u.CreatedAt,
	}
}

func (Connector) ToTokens(access, refresh string, accessTTL time.Duration, includeRefresh bool) TokensResponse {
	resp := TokensResponse{
		AccessToken: access, TokenType: "Bearer",
		ExpiresInSeconds: int64(accessTTL.Seconds()),
	}
	if includeRefresh {
		resp.RefreshToken = refresh
	}
	return resp
}

func (Connector) ToPermissionResponse(p entities.Permission) PermissionResponse {
	return PermissionResponse{ID: p.ID.String(), Code: p.Code, Name: p.Name, Description: p.Description, Kind: p.Kind}
}

func (Connector) ToRoleResponse(r entities.Role, permissions []entities.Permission) RoleResponse {
	perms := make([]PermissionResponse, 0, len(permissions))
	for _, p := range permissions {
		perms = append(perms, Connector{}.ToPermissionResponse(p))
	}
	return RoleResponse{
		ID: r.ID.String(), Slug: r.Slug, Name: r.Name, Description: r.Description,
		IsOwner: r.IsOwner, IsSystem: r.IsSystem, Permissions: perms, CreatedAt: r.CreatedAt,
	}
}

func (Connector) ToMenuSectionResponse(s entities.MenuSection) MenuSectionResponse {
	return MenuSectionResponse{ID: s.ID.String(), Key: s.Key, Title: s.Title, SortOrder: s.SortOrder, IsActive: s.IsActive}
}

func (Connector) ToMenuResponse(m entities.Menu, permissionCodes map[uuid.UUID]string) MenuResponse {
	actions := make([]MenuActionResponse, 0, len(m.Actions))
	for _, a := range m.Actions {
		actions = append(actions, MenuActionResponse{
			ID: a.ID.String(), Key: a.Key, Label: a.Label, SortOrder: a.SortOrder,
			Permission: permissionCodes[a.PermissionID],
		})
	}
	permissionID := ""
	if m.PermissionID != nil {
		permissionID = m.PermissionID.String()
	}
	return MenuResponse{
		ID: m.ID.String(), SectionID: m.SectionID.String(), Key: m.Key, Label: m.Label,
		MobileLabel: m.MobileLabel, Href: m.Href, Icon: m.Icon, SortOrder: m.SortOrder,
		IsActive: m.IsActive, PermissionID: permissionID, Actions: actions,
	}
}

func (Connector) ToNavigation(n entities.Navigation) NavigationResponse {
	sections := make([]NavigationSectionResponse, 0, len(n.Sections))
	for _, s := range n.Sections {
		items := make([]NavigationItemResponse, 0, len(s.Items))
		for _, item := range s.Items {
			actions := make([]NavigationActionResponse, 0, len(item.Actions))
			for _, a := range item.Actions {
				actions = append(actions, NavigationActionResponse{Key: a.Key, Label: a.Label, Permission: a.Permission})
			}
			items = append(items, NavigationItemResponse{
				ID: item.ID, Label: item.Label, MobileLabel: item.MobileLabel,
				Href: item.Href, Icon: item.Icon, End: item.End, Actions: actions,
			})
		}
		sections = append(sections, NavigationSectionResponse{ID: s.ID, Title: s.Title, Items: items})
	}
	return NavigationResponse{
		BrandTitle: n.BrandTitle, MobileBrandTitle: n.MobileBrandTitle, Sections: sections,
	}
}
