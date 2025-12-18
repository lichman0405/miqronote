package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"miqronote/models"
	"os"
	"path/filepath"
	"strings"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// App struct
type App struct {
	ctx context.Context
	db  *gorm.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.initDB()
}

func (a *App) initDB() {
	userHome, _ := os.UserHomeDir()
	dbDir := filepath.Join(userHome, ".miqronote")
	_ = os.MkdirAll(dbDir, 0755)
	dbPath := filepath.Join(dbDir, "data.db")

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database", err)
	}

	// Migrate the schema
	err = db.AutoMigrate(&models.Page{}, &models.Block{}, &models.Property{}, &models.PropertyValue{}, &models.Template{})
	if err != nil {
		log.Fatal("failed to migrate database", err)
	}

	a.db = db
}

// GetPages returns a list of top-level pages
func (a *App) GetPages() ([]models.Page, error) {
	var pages []models.Page
	err := a.db.Where("parent_id IS NULL").Order("\"order\" asc").Find(&pages).Error
	return pages, err
}

// CreatePage creates a new page
func (a *App) CreatePage(title string, parentID *string) (models.Page, error) {
	page := models.Page{
		ID:       uuid.New().String(),
		Title:    title,
		ParentID: parentID,
		Type:     "document",
	}
	err := a.db.Create(&page).Error
	return page, err
}

// GetPage returns a page with its blocks and properties
func (a *App) GetPage(id string) (models.Page, error) {
	var page models.Page
	err := a.db.Preload("Blocks", func(db *gorm.DB) *gorm.DB {
		return db.Order("\"order\" asc")
	}).Preload("Properties").First(&page, "id = ?", id).Error
	return page, err
}

// UpdatePageType changes a page between document and database
func (a *App) UpdatePageType(id string, pageType string) error {
	return a.db.Model(&models.Page{}).Where("id = ?", id).Update("type", pageType).Error
}

// GetDatabaseEntries returns all sub-pages of a database with their property values
func (a *App) GetDatabaseEntries(databaseID string) ([]models.Page, error) {
	var entries []models.Page
	err := a.db.Where("parent_id = ?", databaseID).Order("\"order\" asc").Find(&entries).Error
	return entries, err
}

// GetProperties returns all properties for a database
func (a *App) GetProperties(pageID string) ([]models.Property, error) {
	var props []models.Property
	err := a.db.Where("page_id = ?", pageID).Find(&props).Error
	return props, err
}

// UpdateProperty creates or updates a property
func (a *App) UpdateProperty(prop models.Property) (models.Property, error) {
	if prop.ID == "" {
		prop.ID = uuid.New().String()
	}
	err := a.db.Save(&prop).Error
	return prop, err
}

// DeleteProperty removes a property and its values
func (a *App) DeleteProperty(id string) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.PropertyValue{}, "property_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Property{}, "id = ?", id).Error
	})
}

// UpdatePropertyValue sets a value for a specific property on a page
func (a *App) UpdatePropertyValue(pageID string, propID string, value string) error {
	var pv models.PropertyValue
	err := a.db.Where("page_id = ? AND property_id = ?", pageID, propID).First(&pv).Error
	if err != nil {
		pv = models.PropertyValue{
			ID:         uuid.New().String(),
			PageID:     pageID,
			PropertyID: propID,
			Value:      value,
		}
		return a.db.Create(&pv).Error
	}
	return a.db.Model(&pv).Update("value", value).Error
}

// GetPropertyValuesForPage returns all property values for a specific entry
func (a *App) GetPropertyValues(pageID string) ([]models.PropertyValue, error) {
	var results []models.PropertyValue
	err := a.db.Where("page_id = ?", pageID).Find(&results).Error
	return results, err
}

// SavePage updates page metadata
func (a *App) SavePage(page models.Page) error {
	return a.db.Save(&page).Error
}

// UpdateBlocks updates all blocks for a page
func (a *App) UpdateBlocks(pageID string, blocks []models.Block) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Block{}, "page_id = ?", pageID).Error; err != nil {
			return err
		}
		for i := range blocks {
			blocks[i].PageID = pageID
			if blocks[i].ID == "" {
				blocks[i].ID = uuid.New().String()
			}
			blocks[i].Order = i
		}
		if len(blocks) > 0 {
			if err := tx.Create(&blocks).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DeletePage deletes a page and its related data
func (a *App) DeletePage(id string) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Block{}, "page_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Property{}, "page_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.PropertyValue{}, "page_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Page{}, "id = ?", id).Error
	})
}

// SearchPages searches for pages by title
func (a *App) SearchPages(query string) ([]models.Page, error) {
	var pages []models.Page
	err := a.db.Where("title LIKE ?", "%"+query+"%").Limit(10).Find(&pages).Error
	return pages, err
}

// UpdatePageOrder updates the order of multiple pages
func (a *App) UpdatePageOrder(pageIDs []string) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		for i, id := range pageIDs {
			if err := tx.Model(&models.Page{}).Where("id = ?", id).Update("order", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Greet returns a greeting
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetTemplates returns all templates
func (a *App) GetTemplates() ([]models.Template, error) {
	var templates []models.Template
	err := a.db.Order("created_at desc").Find(&templates).Error
	return templates, err
}

// SaveAsTemplate saves a page as a template
func (a *App) SaveAsTemplate(pageID string, name string, description string) (models.Template, error) {
	// Get the page with blocks
	var page models.Page
	err := a.db.Preload("Blocks", func(db *gorm.DB) *gorm.DB {
		return db.Order("\"order\" asc")
	}).First(&page, "id = ?", pageID).Error
	if err != nil {
		return models.Template{}, err
	}

	// Serialize blocks to JSON
	blocksJSON, _ := json.Marshal(page.Blocks)

	template := models.Template{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Icon:        page.Icon,
		Type:        page.Type,
		Content:     string(blocksJSON),
	}

	err = a.db.Create(&template).Error
	return template, err
}

// CreateFromTemplate creates a new page from a template
func (a *App) CreateFromTemplate(templateID string, title string) (models.Page, error) {
	var template models.Template
	err := a.db.First(&template, "id = ?", templateID).Error
	if err != nil {
		return models.Page{}, err
	}

	// Create new page
	page := models.Page{
		ID:    uuid.New().String(),
		Title: title,
		Icon:  template.Icon,
		Type:  template.Type,
	}
	err = a.db.Create(&page).Error
	if err != nil {
		return models.Page{}, err
	}

	// Create blocks from template content
	var blocks []models.Block
	json.Unmarshal([]byte(template.Content), &blocks)

	for i := range blocks {
		blocks[i].ID = uuid.New().String()
		blocks[i].PageID = page.ID
		blocks[i].Order = i
	}

	if len(blocks) > 0 {
		a.db.Create(&blocks)
	}

	page.Blocks = blocks
	return page, nil
}

// DeleteTemplate removes a template
func (a *App) DeleteTemplate(id string) error {
	return a.db.Delete(&models.Template{}, "id = ?", id).Error
}

// ExportToMarkdown exports a page to Markdown format
func (a *App) ExportToMarkdown(pageID string) (string, error) {
	var page models.Page
	err := a.db.Preload("Blocks", func(db *gorm.DB) *gorm.DB {
		return db.Order("\"order\" asc")
	}).First(&page, "id = ?", pageID).Error
	if err != nil {
		return "", err
	}

	var md strings.Builder
	md.WriteString("# " + page.Title + "\n\n")

	for _, block := range page.Blocks {
		var node map[string]interface{}
		json.Unmarshal([]byte(block.Content), &node)

		switch block.Type {
		case "heading":
			attrs, _ := node["attrs"].(map[string]interface{})
			level := 1
			if l, ok := attrs["level"].(float64); ok {
				level = int(l)
			}
			text := extractText(node)
			md.WriteString(strings.Repeat("#", level) + " " + text + "\n\n")
		case "paragraph":
			text := extractText(node)
			if text != "" {
				md.WriteString(text + "\n\n")
			}
		case "bulletList":
			items := extractListItems(node)
			for _, item := range items {
				md.WriteString("- " + item + "\n")
			}
			md.WriteString("\n")
		case "orderedList":
			items := extractListItems(node)
			for i, item := range items {
				md.WriteString(fmt.Sprintf("%d. %s\n", i+1, item))
			}
			md.WriteString("\n")
		case "taskList":
			items := extractTaskItems(node)
			for _, item := range items {
				checked := " "
				if item.checked {
					checked = "x"
				}
				md.WriteString(fmt.Sprintf("- [%s] %s\n", checked, item.text))
			}
			md.WriteString("\n")
		case "codeBlock":
			attrs, _ := node["attrs"].(map[string]interface{})
			lang := ""
			if l, ok := attrs["language"].(string); ok {
				lang = l
			}
			text := extractText(node)
			md.WriteString("```" + lang + "\n" + text + "\n```\n\n")
		case "blockquote":
			text := extractText(node)
			md.WriteString("> " + text + "\n\n")
		case "horizontalRule":
			md.WriteString("---\n\n")
		case "image":
			attrs, _ := node["attrs"].(map[string]interface{})
			src := ""
			if s, ok := attrs["src"].(string); ok {
				src = s
			}
			md.WriteString("![Image](" + src + ")\n\n")
		default:
			text := extractText(node)
			if text != "" {
				md.WriteString(text + "\n\n")
			}
		}
	}

	return md.String(), nil
}

type taskItem struct {
	text    string
	checked bool
}

func extractText(node map[string]interface{}) string {
	content, ok := node["content"].([]interface{})
	if !ok {
		return ""
	}
	var text strings.Builder
	for _, c := range content {
		if cMap, ok := c.(map[string]interface{}); ok {
			if cMap["type"] == "text" {
				if t, ok := cMap["text"].(string); ok {
					text.WriteString(t)
				}
			} else if cMap["type"] == "hardBreak" {
				text.WriteString("\n")
			} else {
				text.WriteString(extractText(cMap))
			}
		}
	}
	return text.String()
}

func extractListItems(node map[string]interface{}) []string {
	content, ok := node["content"].([]interface{})
	if !ok {
		return nil
	}
	var items []string
	for _, c := range content {
		if cMap, ok := c.(map[string]interface{}); ok {
			if cMap["type"] == "listItem" {
				text := extractText(cMap)
				items = append(items, text)
			}
		}
	}
	return items
}

func extractTaskItems(node map[string]interface{}) []taskItem {
	content, ok := node["content"].([]interface{})
	if !ok {
		return nil
	}
	var items []taskItem
	for _, c := range content {
		if cMap, ok := c.(map[string]interface{}); ok {
			if cMap["type"] == "taskItem" {
				attrs, _ := cMap["attrs"].(map[string]interface{})
				checked := false
				if ch, ok := attrs["checked"].(bool); ok {
					checked = ch
				}
				text := extractText(cMap)
				items = append(items, taskItem{text: text, checked: checked})
			}
		}
	}
	return items
}

// ImportFromMarkdown creates a new page from Markdown content (simplified)
func (a *App) ImportFromMarkdown(markdown string, title string) (models.Page, error) {
	page := models.Page{
		ID:    uuid.New().String(),
		Title: title,
		Type:  "document",
	}
	err := a.db.Create(&page).Error
	if err != nil {
		return models.Page{}, err
	}

	// Simple parse: treat each line/paragraph as a block
	lines := strings.Split(markdown, "\n")
	var blocks []models.Block
	order := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var blockType string
		var content map[string]interface{}

		if strings.HasPrefix(line, "# ") {
			blockType = "heading"
			content = map[string]interface{}{
				"type":  "heading",
				"attrs": map[string]interface{}{"level": 1},
				"content": []interface{}{
					map[string]interface{}{"type": "text", "text": strings.TrimPrefix(line, "# ")},
				},
			}
		} else if strings.HasPrefix(line, "## ") {
			blockType = "heading"
			content = map[string]interface{}{
				"type":  "heading",
				"attrs": map[string]interface{}{"level": 2},
				"content": []interface{}{
					map[string]interface{}{"type": "text", "text": strings.TrimPrefix(line, "## ")},
				},
			}
		} else if strings.HasPrefix(line, "### ") {
			blockType = "heading"
			content = map[string]interface{}{
				"type":  "heading",
				"attrs": map[string]interface{}{"level": 3},
				"content": []interface{}{
					map[string]interface{}{"type": "text", "text": strings.TrimPrefix(line, "### ")},
				},
			}
		} else {
			blockType = "paragraph"
			content = map[string]interface{}{
				"type": "paragraph",
				"content": []interface{}{
					map[string]interface{}{"type": "text", "text": line},
				},
			}
		}

		contentJSON, _ := json.Marshal(content)
		blocks = append(blocks, models.Block{
			ID:      uuid.New().String(),
			PageID:  page.ID,
			Type:    blockType,
			Content: string(contentJSON),
			Order:   order,
		})
		order++
	}

	if len(blocks) > 0 {
		a.db.Create(&blocks)
	}

	page.Blocks = blocks
	return page, nil
}

// UploadImage saves a base64-encoded image and returns the file path
func (a *App) UploadImage(base64Data string, filename string) (string, error) {
	userHome, _ := os.UserHomeDir()
	assetsDir := filepath.Join(userHome, ".miqronote", "assets")
	_ = os.MkdirAll(assetsDir, 0755)

	// Generate unique filename
	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".png"
	}
	newFilename := uuid.New().String() + ext
	filePath := filepath.Join(assetsDir, newFilename)

	// Decode base64
	// Remove data URL prefix if present
	if idx := strings.Index(base64Data, ","); idx != -1 {
		base64Data = base64Data[idx+1:]
	}

	data, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return "", err
	}

	// Write file
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return "", err
	}

	return filePath, nil
}
