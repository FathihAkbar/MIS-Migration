package validator

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
)

// ValidateAnnouncement memvalidasi request announcement
// dan mengembalikan map error format Laravel
func ValidateAnnouncement(data map[string]any) map[string][]string {
	errs := map[string][]string{}

	// tag_type
	tagType, _ := data["tag_type"].(string)
	tagType = strings.TrimSpace(tagType)
	if tagType == "" {
		errs["tag_type"] = append(errs["tag_type"], "The tag type field is required.")
	} else if tagType != "penting" && tagType != "info" && tagType != "update" {
		errs["tag_type"] = append(errs["tag_type"], "The selected tag type is invalid.")
	}

	// title
	title, _ := data["title"].(string)
	title = strings.TrimSpace(title)
	if title == "" {
		errs["title"] = append(errs["title"], "The title field is required.")
	} else if len(title) > 150 {
		errs["title"] = append(errs["title"], "The title may not be greater than 150 characters.")
	}

	// description
	desc, _ := data["description"].(string)
	desc = strings.TrimSpace(desc)
	if desc == "" {
		errs["description"] = append(errs["description"], "The description field is required.")
	}

	// published_at
	publishedAt, _ := data["published_at"].(string)
	publishedAt = strings.TrimSpace(publishedAt)
	if publishedAt == "" {
		errs["published_at"] = append(errs["published_at"], "The published at field is required.")
	} else if !isValidDate(publishedAt) {
		errs["published_at"] = append(errs["published_at"], "The published at is not a valid date.")
	}

	// is_active (opsional)
	if val, ok := data["is_active"]; ok && val != nil {
		if !isValidInInt(val, []float64{0, 1}) {
			errs["is_active"] = append(errs["is_active"], "The selected is active is invalid.")
		}
	}

	// sort_order (opsional)
	if val, ok := data["sort_order"]; ok && val != nil {
		if !isInteger(val) {
			errs["sort_order"] = append(errs["sort_order"], "The sort order must be an integer.")
		}
	}

	return errs
}

// ValidateBanner memvalidasi request home banner
func ValidateBanner(data map[string]any, file *multipart.FileHeader) map[string][]string {
	errs := map[string][]string{}

	// title
	title, _ := data["title"].(string)
	title = strings.TrimSpace(title)
	if title == "" {
		errs["title"] = append(errs["title"], "The title field is required.")
	} else if len(title) > 200 {
		errs["title"] = append(errs["title"], "The title may not be greater than 200 characters.")
	}

	// description
	desc, _ := data["description"].(string)
	desc = strings.TrimSpace(desc)
	if desc == "" {
		errs["description"] = append(errs["description"], "The description field is required.")
	}

	// button_label (opsional)
	if val, ok := data["button_label"]; ok {
		label, _ := val.(string)
		if len(strings.TrimSpace(label)) > 50 {
			errs["button_label"] = append(errs["button_label"], "The button label may not be greater than 50 characters.")
		}
	}

	// document_url (opsional)
	if val, ok := data["document_url"]; ok {
		url, _ := val.(string)
		url = strings.TrimSpace(url)
		if url != "" && !isValidURL(url) {
			errs["document_url"] = append(errs["document_url"], "The document url format is invalid.")
		}
		if len(url) > 500 {
			errs["document_url"] = append(errs["document_url"], "The document url may not be greater than 500 characters.")
		}
	}

	// background_image (opsional)
	if file != nil {
		// Cek ukuran maks 5MB
		if file.Size > 5120*1024 {
			errs["background_image"] = append(errs["background_image"], "The background image may not be greater than 5120 kilobytes.")
		}

		// Cek tipe file
		if !isValidImageType(file) {
			errs["background_image"] = append(errs["background_image"], "The background image must be a file of type: jpg, jpeg, png, webp.")
		}
	}

	// is_active (opsional)
	if val, ok := data["is_active"]; ok && val != nil {
		if !isValidInString(fmt.Sprintf("%v", val), []string{"0", "1"}) {
			errs["is_active"] = append(errs["is_active"], "The selected is active is invalid.")
		}
	}

	// remove_background (opsional)
	if val, ok := data["remove_background"]; ok && val != nil {
		if !isValidInString(fmt.Sprintf("%v", val), []string{"0", "1"}) {
			errs["remove_background"] = append(errs["remove_background"], "The selected remove background is invalid.")
		}
	}

	return errs
}

// --- helper functions ---

func isValidDate(s string) bool {
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return false
	}
	if len(parts[0]) != 4 || len(parts[1]) != 2 || len(parts[2]) != 2 {
		return false
	}
	return true
}

func isValidURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func isValidInInt(val any, allowed []float64) bool {
	num, ok := val.(float64)
	if !ok {
		return false
	}
	for _, a := range allowed {
		if num == a {
			return true
		}
	}
	return false
}

func isValidInString(val string, allowed []string) bool {
	for _, a := range allowed {
		if val == a {
			return true
		}
	}
	return false
}

func isInteger(val any) bool {
	switch val.(type) {
	case float64, int, int64:
		return true
	}
	return false
}

func isValidImageType(file *multipart.FileHeader) bool {
	allowedTypes := []string{"image/jpeg", "image/png", "image/webp"}

	f, err := file.Open()
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 512)
	_, err = f.Read(buf)
	if err != nil {
		return false
	}

	contentType := http.DetectContentType(buf)
	for _, t := range allowedTypes {
		if strings.HasPrefix(contentType, t) {
			return true
		}
	}
	return false
}