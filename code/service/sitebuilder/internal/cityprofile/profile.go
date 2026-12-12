package cityprofile

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

const MaxBytes = 32 << 10

type Profile struct {
	SchemaVersion  int             `json:"schema_version,omitempty"`
	Positioning    string          `json:"positioning,omitempty"`
	Overview       string          `json:"overview,omitempty"`
	Audience       string          `json:"audience,omitempty"`
	Advantages     string          `json:"advantages,omitempty"`
	ServiceAreas   string          `json:"service_areas,omitempty"`
	ServiceMethods string          `json:"service_methods,omitempty"`
	ServiceHours   string          `json:"service_hours,omitempty"`
	ResponseTime   string          `json:"response_time,omitempty"`
	Services       []Service       `json:"services,omitempty"`
	Outlets        []Outlet        `json:"outlets,omitempty"`
	Team           []TeamMember    `json:"team,omitempty"`
	Cases          []Case          `json:"cases,omitempty"`
	Events         []Event         `json:"events,omitempty"`
	Certifications []Certification `json:"certifications,omitempty"`
	Contact        Contact         `json:"contact,omitempty"`
	FAQs           []FAQ           `json:"faqs,omitempty"`
}

type Service struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Audience    string `json:"audience,omitempty"`
}

type Outlet struct {
	Name          string `json:"name,omitempty"`
	District      string `json:"district,omitempty"`
	Address       string `json:"address,omitempty"`
	BusinessHours string `json:"business_hours,omitempty"`
	Phone         string `json:"phone,omitempty"`
	Description   string `json:"description,omitempty"`
}

type TeamMember struct {
	Name        string `json:"name,omitempty"`
	Role        string `json:"role,omitempty"`
	Description string `json:"description,omitempty"`
}

type Case struct {
	Title      string `json:"title,omitempty"`
	Industry   string `json:"industry,omitempty"`
	Background string `json:"background,omitempty"`
	Approach   string `json:"approach,omitempty"`
	Result     string `json:"result,omitempty"`
}

type Event struct {
	Title       string `json:"title,omitempty"`
	Date        string `json:"date,omitempty"`
	Description string `json:"description,omitempty"`
}

type Certification struct {
	Name        string `json:"name,omitempty"`
	Scope       string `json:"scope,omitempty"`
	Description string `json:"description,omitempty"`
}

type Contact struct {
	Phone   string `json:"phone,omitempty"`
	Email   string `json:"email,omitempty"`
	WeChat  string `json:"wechat,omitempty"`
	Address string `json:"address,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

type FAQ struct {
	Question string `json:"question,omitempty"`
	Answer   string `json:"answer,omitempty"`
}

func Validate(profile Profile) error {
	if profile.SchemaVersion != 0 && profile.SchemaVersion != 1 {
		return fmt.Errorf("不支持的城市资料版本")
	}
	if err := validateValue(reflect.ValueOf(profile)); err != nil {
		return err
	}
	data, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	if len(data) > MaxBytes {
		return fmt.Errorf("城市资料超过 %d KB", MaxBytes>>10)
	}
	return nil
}

func validateValue(value reflect.Value) error {
	switch value.Kind() {
	case reflect.String:
		if len(value.String()) > 8000 {
			return fmt.Errorf("城市资料字段超过 8000 字节")
		}
	case reflect.Slice:
		if value.Len() > 20 {
			return fmt.Errorf("同类城市资料最多 20 条")
		}
		for i := 0; i < value.Len(); i++ {
			if err := validateValue(value.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if err := validateValue(value.Field(i)); err != nil {
				return err
			}
		}
	}
	return nil
}

func Encode(profile Profile) (string, error) {
	if profile.SchemaVersion == 0 {
		profile.SchemaVersion = 1
	}
	if err := Validate(profile); err != nil {
		return "", err
	}
	data, err := json.Marshal(profile)
	return string(data), err
}

func Decode(stored string) Profile {
	if strings.TrimSpace(stored) == "" {
		return Profile{SchemaVersion: 1}
	}
	var profile Profile
	if json.Unmarshal([]byte(stored), &profile) == nil && profile.SchemaVersion == 1 {
		return profile
	}
	return Profile{SchemaVersion: 1, Overview: stored}
}
