package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"path"
	"regexp"
	"strings"

	"minerva/godex"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx            context.Context
	currentBook    *godex.Book
	currentSection int
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		currentSection: 0,
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SelectBook opens a file dialog to select an EPUB file
func (a *App) SelectBook() (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select EPUB Book",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "EPUB Files (*.epub)",
				Pattern:     "*.epub",
			},
		},
	})

	if err != nil {
		return "", err
	}

	if file == "" {
		return "", fmt.Errorf("no file selected")
	}

	return file, nil
}

// OpenBook opens an EPUB file and returns its metadata
func (a *App) OpenBook(filePath string) (*BookInfo, error) {
	// Close previous book if any
	if a.currentBook != nil {
		a.currentBook.Close()
	}

	// Open the new book
	book, err := godex.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open book: %w", err)
	}

	a.currentBook = book
	a.currentSection = 0

	// Return book info
	return &BookInfo{
		Title:       book.Metadata.Title,
		Authors:     formatAuthors(book.Metadata.Authors),
		Publisher:   book.Metadata.Publisher,
		Language:    formatLanguages(book.Metadata.Language),
		Description: book.Metadata.Description,
		CoverPath:   book.Metadata.CoverImagePath,
		Identifier:  book.Metadata.Identifier,
	}, nil
}

// GetTOC returns the table of contents
func (a *App) GetTOC() ([]TOCItem, error) {
	if a.currentBook == nil {
		return nil, fmt.Errorf("no book open")
	}

	return convertNavPoints(a.currentBook.Navigation.TOC), nil
}

// GetSections returns the list of sections (chapters)
func (a *App) GetSections() ([]SectionInfo, error) {
	if a.currentBook == nil {
		return nil, fmt.Errorf("no book open")
	}

	sections := a.currentBook.GetSections()
	result := make([]SectionInfo, len(sections))

	for i, section := range sections {
		result[i] = SectionInfo{
			Index: section.Index,
			Href:  section.Href,
			ID:    section.ID,
		}
	}

	return result, nil
}

// GetSectionContent returns the HTML content of a section
func (a *App) GetSectionContent(index int) (string, error) {
	if a.currentBook == nil {
		return "", fmt.Errorf("no book open")
	}

	sections := a.currentBook.GetSections()
	if index < 0 || index >= len(sections) {
		return "", fmt.Errorf("invalid section index")
	}

	content, err := sections[index].GetContent()
	if err != nil {
		return "", fmt.Errorf("failed to get section content: %w", err)
	}

	a.currentSection = index

	// Debug: print first 1000 chars of HTML to see structure
	htmlContent := string(content)
	if len(htmlContent) > 1000 {
		fmt.Printf("HTML content (first 1000 chars):\n%s\n...\n", htmlContent[:1000])
	} else {
		fmt.Printf("HTML content:\n%s\n", htmlContent)
	}

	// Process images in the HTML content
	processedContent := a.processImages(htmlContent, sections[index].Href)

	return processedContent, nil
}

// processImages converts image src attributes to base64 data URLs
func (a *App) processImages(html string, sectionHref string) string {
	// Regular expression to find img tags with src attributes (handles both <img> and <img />)
	imgRegex := regexp.MustCompile(`(?i)<img[^>]*?src\s*=\s*["']([^"']+)["'][^>]*?/?>`)

	sectionDir := path.Dir(sectionHref)
	fmt.Printf("Processing images for section: %s (dir: %s)\n", sectionHref, sectionDir)

	// Count how many img tags we find
	matches := imgRegex.FindAllString(html, -1)
	fmt.Printf("Found %d img tags in HTML\n", len(matches))

	return imgRegex.ReplaceAllStringFunc(html, func(match string) string {
		// Extract the src value using submatch from the main regex
		submatch := imgRegex.FindStringSubmatch(match)
		if len(submatch) < 2 {
			fmt.Printf("Could not extract src from img tag: %s\n", match)
			return match
		}

		imgPath := submatch[1]
		fmt.Printf("Found image with src: %s\n", imgPath)

		// Skip if already a data URL or external URL
		if strings.HasPrefix(imgPath, "data:") || strings.HasPrefix(imgPath, "http://") || strings.HasPrefix(imgPath, "https://") {
			fmt.Printf("Skipping external/data URL: %s\n", imgPath)
			return match
		}

		// Resolve the image path relative to the section
		var resolvedPath string
		if strings.HasPrefix(imgPath, "/") {
			resolvedPath = strings.TrimPrefix(imgPath, "/")
		} else {
			resolvedPath = path.Join(sectionDir, imgPath)
		}

		fmt.Printf("Resolved image path: %s -> %s\n", imgPath, resolvedPath)

		// Get the image data from the EPUB
		imgData, err := a.currentBook.GetResource(resolvedPath)
		if err != nil {
			fmt.Printf("ERROR: Failed to get image resource %s: %v\n", resolvedPath, err)
			return match // Return original if image not found
		}

		// Detect MIME type from file extension
		mimeType := getMimeType(resolvedPath)

		// Convert to base64
		base64Data := base64.StdEncoding.EncodeToString(imgData)
		dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data)

		fmt.Printf("Successfully converted image to data URL (size: %d bytes, mime: %s)\n", len(imgData), mimeType)

		// Replace the src attribute in the img tag
		srcRegex := regexp.MustCompile(`src\s*=\s*["'][^"']+["']`)
		return srcRegex.ReplaceAllString(match, fmt.Sprintf(`src="%s"`, dataURL))
	})
}

// getMimeType returns the MIME type based on file extension
func getMimeType(filePath string) string {
	ext := strings.ToLower(path.Ext(filePath))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".webp":
		return "image/webp"
	default:
		return "image/jpeg" // Default fallback
	}
}

// GetCurrentSection returns the current section index
func (a *App) GetCurrentSection() int {
	return a.currentSection
}

// NextSection navigates to the next section
func (a *App) NextSection() (string, error) {
	if a.currentBook == nil {
		return "", fmt.Errorf("no book open")
	}

	sections := a.currentBook.GetSections()
	if a.currentSection >= len(sections)-1 {
		return "", fmt.Errorf("already at last section")
	}

	return a.GetSectionContent(a.currentSection + 1)
}

// PreviousSection navigates to the previous section
func (a *App) PreviousSection() (string, error) {
	if a.currentBook == nil {
		return "", fmt.Errorf("no book open")
	}

	if a.currentSection <= 0 {
		return "", fmt.Errorf("already at first section")
	}

	return a.GetSectionContent(a.currentSection - 1)
}

// BookInfo represents basic book information
type BookInfo struct {
	Title       string `json:"title"`
	Authors     string `json:"authors"`
	Publisher   string `json:"publisher"`
	Language    string `json:"language"`
	Description string `json:"description"`
	CoverPath   string `json:"coverPath"`
	Identifier  string `json:"identifier"`
}

// TOCItem represents a table of contents item
type TOCItem struct {
	Label    string    `json:"label"`
	Href     string    `json:"href"`
	Children []TOCItem `json:"children,omitempty"`
}

// SectionInfo represents basic section information
type SectionInfo struct {
	Index int    `json:"index"`
	Href  string `json:"href"`
	ID    string `json:"id"`
}

// Helper functions

func formatAuthors(authors []godex.Contributor) string {
	if len(authors) == 0 {
		return "Unknown"
	}

	names := make([]string, len(authors))
	for i, author := range authors {
		names[i] = author.Name
	}

	if len(names) == 1 {
		return names[0]
	}

	result := ""
	for i, name := range names {
		if i == len(names)-1 {
			result += " and " + name
		} else if i == 0 {
			result = name
		} else {
			result += ", " + name
		}
	}

	return result
}

func formatLanguages(languages []string) string {
	if len(languages) == 0 {
		return ""
	}
	return languages[0]
}

func convertNavPoints(navPoints []godex.NavPoint) []TOCItem {
	result := make([]TOCItem, len(navPoints))

	for i, np := range navPoints {
		result[i] = TOCItem{
			Label: np.Label,
			Href:  np.Href,
		}

		if len(np.Children) > 0 {
			result[i].Children = convertNavPoints(np.Children)
		}
	}

	return result
}
