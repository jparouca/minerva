package godex

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// parseNavigation parses the navigation structure (EPUB 3 nav.xhtml or EPUB 2 NCX)
func (b *Book) parseNavigation() error {
	// Try EPUB 3 navigation first (nav.xhtml)
	navItem := b.getManifestItemByProperties("nav")
	if navItem != nil {
		return b.parseNavXHTML(navItem.Href)
	}

	// Fallback to EPUB 2 NCX
	// Find NCX file from spine toc attribute or manifest

	// Re-read OPF to get spine toc attribute
	opfData, err := b.readFile(b.OPFPath)
	if err == nil {
		var pkg Package
		if err := xml.Unmarshal(opfData, &pkg); err == nil {
			if pkg.Spine.TOC != "" {
				// Found NCX reference in spine
				ncxItem := b.getManifestItem(pkg.Spine.TOC)
				if ncxItem != nil {
					return b.parseNCX(ncxItem.Href)
				}
			}
		}
	}

	// Last resort: look for .ncx file in manifest
	for _, item := range b.Manifest {
		if item.MediaType == "application/x-dtbncx+xml" || strings.HasSuffix(item.Href, ".ncx") {
			return b.parseNCX(item.Href)
		}
	}

	return fmt.Errorf("no navigation document found")
}

// parseNavXHTML parses EPUB 3 navigation document (nav.xhtml)
func (b *Book) parseNavXHTML(href string) error {
	data, err := b.readFile(href)
	if err != nil {
		return err
	}

	decoder := xml.NewDecoder(strings.NewReader(string(data)))

	var currentNav *[]NavPoint
	var currentLandmarks *[]Landmark
	var navType string
	var stack []navStackItem
	var labelStack []string

	inNav := false
	inOl := false
	depth := 0

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "nav":
				inNav = true
				navType = getAttr(t.Attr, "type")
				if navType == "" {
					// Check epub:type attribute
					navType = getAttrNS(t.Attr, NSEPUB, "type")
				}

				switch navType {
				case "toc":
					currentNav = &b.Navigation.TOC
				case "page-list":
					currentNav = &b.Navigation.PageList
				case "landmarks":
					temp := []Landmark{}
					currentLandmarks = &temp
				default:
					if b.Navigation.Others == nil {
						b.Navigation.Others = make(map[string][]NavPoint)
					}
					temp := []NavPoint{}
					currentNav = &temp
				}

			case "ol":
				if inNav {
					inOl = true
					depth++
				}

			case "li":
				if inOl {
					// Start of a new nav item
					stack = append(stack, navStackItem{depth: depth})
				}

			case "a":
				if inOl && len(stack) > 0 {
					href := getAttr(t.Attr, "href")
					href = b.resolveHref(href)

					// Decode to get label
					var linkContent string
					if err := decoder.DecodeElement(&linkContent, &t); err == nil {
						linkContent = normalizeWhitespace(linkContent)
						labelStack = append(labelStack, linkContent)

						// For landmarks, get the type
						if currentLandmarks != nil {
							landmarkType := getAttr(t.Attr, "type")
							if landmarkType == "" {
								landmarkType = getAttrNS(t.Attr, NSEPUB, "type")
							}
							*currentLandmarks = append(*currentLandmarks, Landmark{
								Type:  landmarkType,
								Label: linkContent,
								Href:  href,
							})
						} else if currentNav != nil {
							// Store in stack for later
							stack[len(stack)-1].label = linkContent
							stack[len(stack)-1].href = href
						}
					}
					continue // Skip the EndElement for 'a'
				}
			}

		case xml.EndElement:
			switch t.Name.Local {
			case "nav":
				inNav = false

				// Save the navigation if it's an "other" type
				if navType != "toc" && navType != "page-list" && navType != "landmarks" && currentNav != nil {
					b.Navigation.Others[navType] = *currentNav
				}

				if currentLandmarks != nil {
					b.Navigation.Landmarks = *currentLandmarks
					currentLandmarks = nil
				}

				currentNav = nil
				stack = nil
				labelStack = nil

			case "ol":
				if inOl {
					depth--
					if depth == 0 {
						inOl = false
					}
				}

			case "li":
				if inOl && len(stack) > 0 {
					// Pop the completed nav point
					item := stack[len(stack)-1]
					stack = stack[:len(stack)-1]

					navPoint := NavPoint{
						Label: item.label,
						Href:  item.href,
					}

					// Add any children
					navPoint.Children = item.children

					// Add to parent or root
					if len(stack) > 0 {
						// Add to parent's children
						stack[len(stack)-1].children = append(stack[len(stack)-1].children, navPoint)
					} else if currentNav != nil {
						// Add to root
						*currentNav = append(*currentNav, navPoint)
					}
				}
			}
		}
	}

	return nil
}

// parseNCX parses EPUB 2 NCX navigation document
func (b *Book) parseNCX(href string) error {
	data, err := b.readFile(href)
	if err != nil {
		return err
	}

	var ncx NCX
	if err := xml.Unmarshal(data, &ncx); err != nil {
		return fmt.Errorf("failed to parse NCX: %w", err)
	}

	// Parse navMap (table of contents)
	b.Navigation.TOC = parseNCXNavPoints(ncx.NavMap.NavPoints, b)

	// Parse pageList
	if ncx.PageList != nil {
		pageList := make([]NavPoint, len(ncx.PageList.PageTargets))
		for i, target := range ncx.PageList.PageTargets {
			pageList[i] = NavPoint{
				Label: normalizeWhitespace(target.NavLabel.Text),
				Href:  b.resolveHref(target.Content.Src),
			}
		}
		b.Navigation.PageList = pageList
	}

	return nil
}

// parseNCXNavPoints recursively parses NCX navigation points
func parseNCXNavPoints(navPoints []NCXNavPoint, b *Book) []NavPoint {
	result := make([]NavPoint, len(navPoints))

	for i, np := range navPoints {
		result[i] = NavPoint{
			Label: normalizeWhitespace(np.NavLabel.Text),
			Href:  b.resolveHref(np.Content.Src),
		}

		if len(np.NavPoints) > 0 {
			result[i].Children = parseNCXNavPoints(np.NavPoints, b)
		}
	}

	return result
}

// navStackItem is used for building navigation hierarchy
type navStackItem struct {
	depth    int
	label    string
	href     string
	children []NavPoint
}

// getAttr gets an attribute value by local name
func getAttr(attrs []xml.Attr, name string) string {
	for _, attr := range attrs {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}

// getAttrNS gets an attribute value by namespace and local name
func getAttrNS(attrs []xml.Attr, namespace, name string) string {
	for _, attr := range attrs {
		if attr.Name.Space == namespace && attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}
