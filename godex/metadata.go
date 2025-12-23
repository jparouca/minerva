package godex

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// parseMetadata extracts metadata from the OPF package document
func (b *Book) parseMetadata(opfData []byte) error {
	var pkg struct {
		XMLName          xml.Name `xml:"package"`
		UniqueIdentifier string   `xml:"unique-identifier,attr"`
		Metadata         struct {
			Title       []dcElement   `xml:"title"`
			Creator     []dcElement   `xml:"creator"`
			Subject     []dcElement   `xml:"subject"`
			Description []dcElement   `xml:"description"`
			Publisher   []dcElement   `xml:"publisher"`
			Contributor []dcElement   `xml:"contributor"`
			Date        []dcElement   `xml:"date"`
			Language    []dcElement   `xml:"language"`
			Identifier  []dcIdentifier `xml:"identifier"`
			Meta        []metaElement  `xml:"meta"`
		} `xml:"metadata"`
	}

	if err := xml.Unmarshal(opfData, &pkg); err != nil {
		return fmt.Errorf("failed to unmarshal OPF: %w", err)
	}

	b.Metadata = Metadata{}

	// Build refinements map
	refinements := make(map[string][]metaElement)
	for _, meta := range pkg.Metadata.Meta {
		if meta.Refines != "" {
			refID := strings.TrimPrefix(meta.Refines, "#")
			refinements[refID] = append(refinements[refID], meta)
		}
	}

	// Identifier (required)
	for _, id := range pkg.Metadata.Identifier {
		if pkg.UniqueIdentifier != "" && id.ID == pkg.UniqueIdentifier {
			b.Metadata.Identifier = normalizeWhitespace(id.Value)
			b.ID = b.Metadata.Identifier
		} else if b.Metadata.Identifier == "" {
			b.Metadata.Identifier = normalizeWhitespace(id.Value)
			b.ID = b.Metadata.Identifier
		}

		// Collect alternative identifiers
		if id.Scheme != "" {
			b.Metadata.AltIdentifiers = append(b.Metadata.AltIdentifiers, Identifier{
				ID:     normalizeWhitespace(id.Value),
				Scheme: id.Scheme,
			})
		}
	}

	// Title (required)
	for _, title := range pkg.Metadata.Title {
		// Check if this is the main title via refinements
		isMainTitle := true
		if title.ID != "" {
			if refs, exists := refinements[title.ID]; exists {
				for _, ref := range refs {
					if ref.Property == "title-type" && normalizeWhitespace(ref.Value) != "main" {
						isMainTitle = false
					}
				}
			}
		}

		if isMainTitle && b.Metadata.Title == "" {
			b.Metadata.Title = normalizeWhitespace(title.Value)

			// Check for file-as
			if title.FileAs != "" {
				b.Metadata.SortAs = title.FileAs
			} else if title.ID != "" {
				if refs, exists := refinements[title.ID]; exists {
					for _, ref := range refs {
						if ref.Property == "file-as" {
							b.Metadata.SortAs = normalizeWhitespace(ref.Value)
						}
					}
				}
			}
		}
	}

	// Language
	for _, lang := range pkg.Metadata.Language {
		b.Metadata.Language = append(b.Metadata.Language, normalizeWhitespace(lang.Value))
	}

	// Description
	if len(pkg.Metadata.Description) > 0 {
		b.Metadata.Description = normalizeWhitespace(pkg.Metadata.Description[0].Value)
	}

	// Publisher
	if len(pkg.Metadata.Publisher) > 0 {
		b.Metadata.Publisher = normalizeWhitespace(pkg.Metadata.Publisher[0].Value)
	}

	// Publication date
	for _, date := range pkg.Metadata.Date {
		if parsedDate, err := parseDate(normalizeWhitespace(date.Value)); err == nil {
			b.Metadata.Published = parsedDate
			break
		}
	}

	// Subject/Keywords
	for _, subj := range pkg.Metadata.Subject {
		b.Metadata.Subject = append(b.Metadata.Subject, normalizeWhitespace(subj.Value))
	}

	// Creators (authors)
	for _, creator := range pkg.Metadata.Creator {
		role := "aut" // Default to author
		if creator.Role != "" {
			role = creator.Role
		} else if creator.ID != "" {
			// Check refinements for role
			if refs, exists := refinements[creator.ID]; exists {
				for _, ref := range refs {
					if ref.Property == "role" {
						role = normalizeWhitespace(ref.Value)
					}
				}
			}
		}

		contributor := Contributor{
			Name: normalizeWhitespace(creator.Value),
			Role: role,
		}

		if creator.FileAs != "" {
			contributor.SortAs = creator.FileAs
		} else if creator.ID != "" {
			if refs, exists := refinements[creator.ID]; exists {
				for _, ref := range refs {
					if ref.Property == "file-as" {
						contributor.SortAs = normalizeWhitespace(ref.Value)
					}
				}
			}
		}

		b.Metadata.Authors = append(b.Metadata.Authors, contributor)
	}

	// Contributors
	for _, contrib := range pkg.Metadata.Contributor {
		contributor := Contributor{
			Name:   normalizeWhitespace(contrib.Value),
			Role:   contrib.Role,
			SortAs: contrib.FileAs,
		}
		b.Metadata.Contributors = append(b.Metadata.Contributors, contributor)
	}

	// EPUB 3 meta properties
	for _, meta := range pkg.Metadata.Meta {
		if meta.Refines != "" {
			continue // Skip refinements, already processed
		}

		switch meta.Property {
		case "dcterms:modified":
			if parsedDate, err := parseDate(normalizeWhitespace(meta.Value)); err == nil {
				b.Metadata.Modified = parsedDate
			}
		case "belongs-to-collection":
			b.Metadata.Collection = append(b.Metadata.Collection, normalizeWhitespace(meta.Value))
		}

		// Calibre metadata (legacy)
		if meta.Name != "" && meta.Content != "" {
			switch meta.Name {
			case "calibre:series":
				b.Metadata.Series = meta.Content
			case "calibre:series_index":
				if idx, err := strconv.ParseFloat(meta.Content, 64); err == nil {
					b.Metadata.SeriesIndex = idx
				}
			case "calibre:title_sort":
				if b.Metadata.SortAs == "" {
					b.Metadata.SortAs = meta.Content
				}
			}
		}
	}

	// Find cover image
	b.findCoverImage()

	return nil
}

// Dublin Core element with OPF attributes
type dcElement struct {
	Value  string `xml:",chardata"`
	ID     string `xml:"id,attr"`
	FileAs string `xml:"http://www.idpf.org/2007/opf file-as,attr"`
	Role   string `xml:"http://www.idpf.org/2007/opf role,attr"`
}

// Dublin Core identifier with scheme
type dcIdentifier struct {
	Value  string `xml:",chardata"`
	ID     string `xml:"id,attr"`
	Scheme string `xml:"http://www.idpf.org/2007/opf scheme,attr"`
}

// OPF metadata element
type metaElement struct {
	Value    string `xml:",chardata"`
	ID       string `xml:"id,attr"`
	Property string `xml:"property,attr"`
	Refines  string `xml:"refines,attr"`
	Scheme   string `xml:"scheme,attr"`

	// EPUB 2 legacy
	Name    string `xml:"name,attr"`
	Content string `xml:"content,attr"`
}

// findCoverImage locates the cover image
func (b *Book) findCoverImage() {
	// Method 1: Look for item with "cover-image" property (EPUB 3)
	if item := b.getManifestItemByProperties("cover-image"); item != nil {
		b.Metadata.CoverImageID = item.ID
		b.Metadata.CoverImagePath = item.Href
		return
	}

	// Method 2: Look in guide for "cover" reference (EPUB 2)
	for _, guide := range b.Guide {
		if guide.Type == "cover" {
			if item := b.getManifestItemByHref(guide.Href); item != nil {
				b.Metadata.CoverImageID = item.ID
				b.Metadata.CoverImagePath = item.Href
				return
			}
		}
	}

	// Method 3: Look for meta with name="cover" (EPUB 2)
	// Parse OPF again to find cover meta
	opfData, err := b.readFile(b.OPFPath)
	if err != nil {
		return
	}

	decoder := xml.NewDecoder(strings.NewReader(string(opfData)))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return
		}

		if se, ok := token.(xml.StartElement); ok {
			if se.Name.Local == "meta" {
				var name, content string
				for _, attr := range se.Attr {
					if attr.Name.Local == "name" {
						name = attr.Value
					}
					if attr.Name.Local == "content" {
						content = attr.Value
					}
				}
				if name == "cover" && content != "" {
					if item := b.getManifestItem(content); item != nil {
						b.Metadata.CoverImageID = item.ID
						b.Metadata.CoverImagePath = item.Href
						return
					}
				}
			}
		}
	}
}

// normalizeWhitespace normalizes whitespace according to WHATWG INFRA spec
func normalizeWhitespace(s string) string {
	// Collapse sequences of whitespace to single space
	s = strings.Join(strings.Fields(s), " ")
	// Trim leading/trailing
	return strings.TrimSpace(s)
}

// parseDate attempts to parse various date formats
func parseDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)

	// Try common formats
	formats := []string{
		time.RFC3339,
		"2006-01-02",
		"2006-01",
		"2006",
		"2006-01-02T15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}
