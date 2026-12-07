package domain

import "time"

type Setting struct {
	ID                  int        `json:"id" db:"id"`
	WebsiteTitle        string     `json:"website_title" db:"website_title"`
	WebsiteDescription  string     `json:"website_description" db:"website_description"`
	IsMaintenance       bool       `json:"is_maintenance" db:"is_maintenance"`
	Maintenance_Message string     `json:"maintenance_message" db:"maintenance_message"`
	IsDefault           bool       `json:"is_default" db:"is_default"`
	AllowRegistration   bool       `json:"allow_registration" db:"allow_registration"`
	LogoUrl             string     `json:"logo_url" db:"logo_url"`
	DefaultLanguage     string     `json:"default_language" db:"default_language"`
	Timezone            string     `json:"timezone" db:"timezone"`
	SupportEmail        string     `json:"support_email" db:"support_email"`
	SupportNumber       string     `json:"support_number" db:"support_number"`
	CreatedBy           string     `json:"created_by" db:"created_by"`
	UpdatedBy           string     `json:"updated_by" db:"updated_by"`
	DeletedBy           *string    `json:"deleted_by,omitempty" db:"deleted_by"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}
