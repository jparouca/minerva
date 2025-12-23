package godex

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strings"
)

// Open opens an EPUB file and parses its structure
func Open(filePath string) (*Book, error) {
	// Open the EPUB file as a ZIP archive
	rc, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open EPUB file: %w", err)
	}

	book := &Book{
		FilePath: filePath,
		archive:  rc,
	}

	// Step 1: Parse META-INF/container.xml to find the OPF file
	if err := book.parseContainer(); err != nil {
		rc.Close()
		return nil, fmt.Errorf("failed to parse container: %w", err)
	}

	// Step 2: Parse the OPF (package document)
	if err := book.parseOPF(); err != nil {
		rc.Close()
		return nil, fmt.Errorf("failed to parse OPF: %w", err)
	}

	// Step 3: Parse navigation (NCX or nav.xhtml)
	if err := book.parseNavigation(); err != nil {
		// Navigation parsing is not critical, log but don't fail
		fmt.Printf("Warning: failed to parse navigation: %v\n", err)
	}

	return book, nil
}

// Close closes the EPUB archive
func (b *Book) Close() error {
	if rc, ok := b.archive.(*zip.ReadCloser); ok {
		return rc.Close()
	}
	return nil
}

// parseContainer reads META-INF/container.xml to locate the OPF file
func (b *Book) parseContainer() error {
	data, err := b.readFile("META-INF/container.xml")
	if err != nil {
		return fmt.Errorf("container.xml not found: %w", err)
	}

	var container Container
	if err := xml.Unmarshal(data, &container); err != nil {
		return fmt.Errorf("failed to parse container.xml: %w", err)
	}

	// Find the OPF rootfile
	for _, rf := range container.RootFiles {
		if rf.MediaType == "application/oebps-package+xml" {
			b.OPFPath = rf.FullPath
			return nil
		}
	}

	return fmt.Errorf("no OPF file found in container.xml")
}

// parseOPF parses the package document (content.opf)
func (b *Book) parseOPF() error {
	data, err := b.readFile(b.OPFPath)
	if err != nil {
		return fmt.Errorf("OPF file not found: %w", err)
	}

	var pkg Package
	if err := xml.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("failed to parse OPF: %w", err)
	}

	// Parse metadata
	if err := b.parseMetadata(data); err != nil {
		return fmt.Errorf("failed to parse metadata: %w", err)
	}

	// Parse manifest
	b.Manifest = make([]ManifestItem, len(pkg.Manifest.Items))
	for i, item := range pkg.Manifest.Items {
		b.Manifest[i] = ManifestItem{
			ID:           item.ID,
			Href:         b.resolveHref(item.Href),
			MediaType:    item.MediaType,
			Properties:   splitProperties(item.Properties),
			MediaOverlay: item.MediaOverlay,
		}
	}

	// Parse spine
	b.PageProgressionDirection = pkg.Spine.PageProgressionDirection
	if b.PageProgressionDirection == "" {
		b.PageProgressionDirection = "default"
	}

	b.Spine = make([]SpineItem, len(pkg.Spine.ItemRefs))
	for i, itemRef := range pkg.Spine.ItemRefs {
		linear := itemRef.Linear != "no"
		b.Spine[i] = SpineItem{
			IDRef:      itemRef.IDRef,
			ID:         itemRef.ID,
			Linear:     linear,
			Properties: splitProperties(itemRef.Properties),
		}
	}

	// Parse guide (EPUB 2)
	if pkg.Guide != nil {
		b.Guide = make([]GuideItem, len(pkg.Guide.References))
		for i, ref := range pkg.Guide.References {
			b.Guide[i] = GuideItem{
				Type:  ref.Type,
				Title: ref.Title,
				Href:  b.resolveHref(ref.Href),
			}
		}
	}

	return nil
}

// GetSections returns an array of Section objects representing content documents
func (b *Book) GetSections() []Section {
	sections := make([]Section, len(b.Spine))

	for i, spineItem := range b.Spine {
		item := b.getManifestItem(spineItem.IDRef)
		if item == nil {
			continue
		}

		pageSpread := getPageSpread(spineItem.Properties)

		sections[i] = Section{
			Index:      i,
			ID:         item.ID,
			Href:       item.Href,
			MediaType:  item.MediaType,
			Linear:     spineItem.Linear,
			PageSpread: pageSpread,
			book:       b,
		}
	}

	return sections
}

// GetSectionContent loads the content of a section
func (s *Section) GetContent() ([]byte, error) {
	return s.book.readFile(s.Href)
}

// GetResource reads a resource file from the EPUB by its path
func (b *Book) GetResource(resourcePath string) ([]byte, error) {
	// Clean the path
	cleanPath := path.Clean(resourcePath)

	// Try to read the file directly first
	data, err := b.readFile(cleanPath)
	if err == nil {
		return data, nil
	}

	// If not found, try resolving relative to OPF directory
	resolvedPath := b.resolveHref(resourcePath)
	return b.readFile(resolvedPath)
}

// getManifestItem finds a manifest item by ID
func (b *Book) getManifestItem(id string) *ManifestItem {
	for i := range b.Manifest {
		if b.Manifest[i].ID == id {
			return &b.Manifest[i]
		}
	}
	return nil
}

// getManifestItemByHref finds a manifest item by href
func (b *Book) getManifestItemByHref(href string) *ManifestItem {
	for i := range b.Manifest {
		if b.Manifest[i].Href == href {
			return &b.Manifest[i]
		}
	}
	return nil
}

// getManifestItemByProperties finds the first manifest item with a specific property
func (b *Book) getManifestItemByProperties(property string) *ManifestItem {
	for i := range b.Manifest {
		for _, prop := range b.Manifest[i].Properties {
			if prop == property {
				return &b.Manifest[i]
			}
		}
	}
	return nil
}

// resolveHref resolves a relative href to an absolute path within the EPUB
func (b *Book) resolveHref(href string) string {
	// Remove fragment identifier
	if idx := strings.Index(href, "#"); idx != -1 {
		href = href[:idx]
	}

	// If already absolute (starts with /), return as is
	if strings.HasPrefix(href, "/") {
		return strings.TrimPrefix(href, "/")
	}

	// Resolve relative to OPF directory
	opfDir := path.Dir(b.OPFPath)
	if opfDir == "." {
		return href
	}

	return path.Join(opfDir, href)
}

// readFile reads a file from the EPUB archive
func (b *Book) readFile(filePath string) ([]byte, error) {
	rc, ok := b.archive.(*zip.ReadCloser)
	if !ok {
		return nil, fmt.Errorf("invalid archive type")
	}

	for _, f := range rc.File {
		if f.Name == filePath {
			reader, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer reader.Close()

			return io.ReadAll(reader)
		}
	}

	return nil, fmt.Errorf("file not found: %s", filePath)
}

// splitProperties splits a space-separated properties string
func splitProperties(props string) []string {
	if props == "" {
		return nil
	}
	parts := strings.Fields(props)
	if len(parts) == 0 {
		return nil
	}
	return parts
}

// getPageSpread determines the page spread from properties
func getPageSpread(properties []string) string {
	for _, prop := range properties {
		switch prop {
		case "page-spread-left", "rendition:page-spread-left":
			return "left"
		case "page-spread-right", "rendition:page-spread-right":
			return "right"
		case "page-spread-center", "rendition:page-spread-center":
			return "center"
		}
	}
	return "none"
}
