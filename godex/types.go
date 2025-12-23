package godex

import (
	"encoding/xml"
	"time"
)

// XML Namespaces used in EPUB documents
const (
	NSContainer = "urn:oasis:names:tc:opendocument:xmlns:container"
	NSXHTML     = "http://www.w3.org/1999/xhtml"
	NSOPF       = "http://www.idpf.org/2007/opf"
	NSEPUB      = "http://www.idpf.org/2007/ops"
	NSDC        = "http://purl.org/dc/elements/1.1/"
	NSDCTERMS   = "http://purl.org/dc/terms/"
	NSNCX       = "http://www.daisy.org/z3986/2005/ncx/"
)

// Book represents a parsed EPUB book with all its metadata and content structure
type Book struct {
	// Path to the EPUB file
	FilePath string

	// Unique identifier for the book
	ID string

	// Root path of the OPF file within the EPUB (e.g., "OEBPS/content.opf")
	OPFPath string

	// Metadata extracted from the OPF
	Metadata Metadata

	// Manifest of all resources in the book
	Manifest []ManifestItem

	// Spine defines the reading order
	Spine []SpineItem

	// Navigation structure (table of contents)
	Navigation Navigation

	// Guide/Landmarks for EPUB 2 compatibility
	Guide []GuideItem

	// Page progression direction ("ltr", "rtl", "default")
	PageProgressionDirection string

	// Reference to the ZIP archive for lazy loading
	archive interface{} // Will be *zip.ReadCloser
}

// Metadata contains all book metadata from Dublin Core and EPUB-specific fields
type Metadata struct {
	// Core Dublin Core metadata
	Title       string
	SortAs      string
	Subtitle    string
	Language    []string
	Identifier  string
	Description string
	Publisher   string
	Published   time.Time
	Modified    time.Time

	// Contributors
	Authors      []Contributor
	Contributors []Contributor

	// Classification
	Subject []string

	// Series/Collection information
	Series     string
	SeriesIndex float64
	Collection []string

	// Cover image
	CoverImageID   string
	CoverImagePath string

	// Additional identifiers (ISBN, DOI, etc.)
	AltIdentifiers []Identifier
}

// Contributor represents an author, editor, illustrator, etc.
type Contributor struct {
	Name   string
	SortAs string
	Role   string // Dublin Core relator code (e.g., "aut", "edt", "ill")
}

// Identifier represents book identifiers (ISBN, DOI, UUID, etc.)
type Identifier struct {
	ID     string
	Scheme string // "ISBN", "DOI", "UUID", etc.
}

// ManifestItem represents a resource in the EPUB manifest
type ManifestItem struct {
	ID           string
	Href         string
	MediaType    string
	Properties   []string
	MediaOverlay string
}

// SpineItem represents an item in the reading order
type SpineItem struct {
	IDRef      string
	ID         string
	Linear     bool
	Properties []string
}

// Navigation contains the table of contents and other navigation structures
type Navigation struct {
	// Table of Contents
	TOC []NavPoint

	// Page list (for print page numbers)
	PageList []NavPoint

	// Landmarks (EPUB 3)
	Landmarks []Landmark

	// Other navigation types
	Others map[string][]NavPoint
}

// NavPoint represents a navigation point (chapter, section, etc.)
type NavPoint struct {
	Label    string
	Href     string
	Children []NavPoint
}

// Landmark represents an EPUB 3 landmark with semantic type
type Landmark struct {
	Type  string // "toc", "bodymatter", "bibliography", etc.
	Label string
	Href  string
}

// GuideItem represents an EPUB 2 guide reference
type GuideItem struct {
	Type  string
	Title string
	Href  string
}

// Section represents a content document (chapter) with lazy loading capability
type Section struct {
	Index      int
	ID         string
	Href       string
	MediaType  string
	Linear     bool
	PageSpread string // "left", "right", "center", "none"

	// For lazy loading
	book *Book
}

// Container.xml structures
type Container struct {
	XMLName   xml.Name   `xml:"container"`
	Namespace string     `xml:"xmlns,attr"`
	RootFiles []RootFile `xml:"rootfiles>rootfile"`
}

type RootFile struct {
	FullPath  string `xml:"full-path,attr"`
	MediaType string `xml:"media-type,attr"`
}

// Package (OPF) structures
type Package struct {
	XMLName               xml.Name  `xml:"package"`
	Version               string    `xml:"version,attr"`
	UniqueIdentifier      string    `xml:"unique-identifier,attr"`
	Prefix                string    `xml:"prefix,attr"`
	Metadata              OPFMetadata
	Manifest              OPFManifest
	Spine                 OPFSpine
	Guide                 *OPFGuide
}

type OPFMetadata struct {
	XMLName xml.Name `xml:"metadata"`
	DC      []xml.Token `xml:",any"`
}

type OPFManifest struct {
	XMLName xml.Name      `xml:"manifest"`
	Items   []OPFManifestItem `xml:"item"`
}

type OPFManifestItem struct {
	ID           string `xml:"id,attr"`
	Href         string `xml:"href,attr"`
	MediaType    string `xml:"media-type,attr"`
	Properties   string `xml:"properties,attr"`
	MediaOverlay string `xml:"media-overlay,attr"`
}

type OPFSpine struct {
	XMLName                  xml.Name `xml:"spine"`
	TOC                      string   `xml:"toc,attr"` // NCX file ID for EPUB 2
	PageProgressionDirection string   `xml:"page-progression-direction,attr"`
	ItemRefs                 []OPFSpineItemRef `xml:"itemref"`
}

type OPFSpineItemRef struct {
	IDRef      string `xml:"idref,attr"`
	ID         string `xml:"id,attr"`
	Linear     string `xml:"linear,attr"` // "yes" or "no"
	Properties string `xml:"properties,attr"`
}

type OPFGuide struct {
	XMLName    xml.Name        `xml:"guide"`
	References []OPFGuideReference `xml:"reference"`
}

type OPFGuideReference struct {
	Type  string `xml:"type,attr"`
	Title string `xml:"title,attr"`
	Href  string `xml:"href,attr"`
}

// NCX (EPUB 2 Navigation) structures
type NCX struct {
	XMLName  xml.Name `xml:"http://www.daisy.org/z3986/2005/ncx/ ncx"`
	NavMap   NCXNavMap
	PageList *NCXPageList
}

type NCXNavMap struct {
	XMLName   xml.Name      `xml:"http://www.daisy.org/z3986/2005/ncx/ navMap"`
	NavPoints []NCXNavPoint `xml:"http://www.daisy.org/z3986/2005/ncx/ navPoint"`
}

type NCXNavPoint struct {
	ID        string `xml:"id,attr"`
	PlayOrder string `xml:"playOrder,attr"`
	NavLabel  NCXNavLabel
	Content   NCXContent
	NavPoints []NCXNavPoint `xml:"http://www.daisy.org/z3986/2005/ncx/ navPoint"`
}

type NCXNavLabel struct {
	XMLName xml.Name `xml:"http://www.daisy.org/z3986/2005/ncx/ navLabel"`
	Text    string   `xml:"http://www.daisy.org/z3986/2005/ncx/ text"`
}

type NCXContent struct {
	XMLName xml.Name `xml:"http://www.daisy.org/z3986/2005/ncx/ content"`
	Src     string   `xml:"src,attr"`
}

type NCXPageList struct {
	XMLName     xml.Name        `xml:"http://www.daisy.org/z3986/2005/ncx/ pageList"`
	PageTargets []NCXPageTarget `xml:"http://www.daisy.org/z3986/2005/ncx/ pageTarget"`
}

type NCXPageTarget struct {
	Type     string `xml:"type,attr"`
	Value    string `xml:"value,attr"`
	NavLabel NCXNavLabel
	Content  NCXContent
}
