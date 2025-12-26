import { useState, useEffect, useRef, useCallback } from 'react';
import { usePageCalculation } from '../hooks/use-page-calculation';
import { GetTOC, GetSectionContent, GetSections } from "../../wailsjs/go/main/App";
import { main } from "../../wailsjs/go/models";
import { Button } from './ui/button';
import { ChevronLeft, ChevronRight, List } from 'lucide-react';
import { Menu, MenuTrigger, MenuPopup } from './ui/menu';
import { TableContentsMenu } from './table-of-contents';
import { cn } from '../lib/utils';
import { Label } from './ui/label';

interface ReaderProps {
  book: main.BookInfo;
}

export function Reader({ book }: ReaderProps) {
  const [toc, setTOC] = useState<main.TOCItem[]>([]);
  const [content, setContent] = useState<string>('');
  const [currentPage, setCurrentPage] = useState<number>(0);
  const [totalPages, setTotalPages] = useState<number>(1);
  const [pageWidth, setPageWidth] = useState<number>(0);
  const [isTOCOpen, setIsTOCOpen] = useState<boolean>(false);
  const [previousPage, setPreviousPage] = useState<number | null>(null);

  const containerRef = useRef<HTMLDivElement>(null);
  const paddedRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);

  // Helper function to extract body content from HTML
  const extractBodyContent = (html: string): string => {
    const parser = new DOMParser();
    const doc = parser.parseFromString(html, 'text/html');
    const body = doc.body;

    return body ? body.innerHTML : html;
  };

  // Load book content when component mounts
  useEffect(() => {
    const loadBook = async () => {
      try {
        const tocData = await GetTOC();
        setTOC(tocData || []);

        // Load ALL sections and concatenate them
        const sections = await GetSections();
        let fullContent = `<style>
          /* Default text color for all content */
          .section-boundary {
            color: hsl(var(--primary));
            break-before: column;
            -webkit-column-break-before: always;
            page-break-before: always;
            padding-top: 0;
          }
          .section-boundary:first-child {
            break-before: auto;
            -webkit-column-break-before: auto;
            page-break-before: auto;
          }
          .section-boundary h1,
          .section-boundary h2,
          .section-boundary h3 {
            margin-top: 0 !important;
            padding-top: 0 !important;
            color: hsl(var(--primary));
          }
          .section-boundary h1:first-child,
          .section-boundary h2:first-child,
          .section-boundary h3:first-child {
            margin-bottom: 2rem !important;
          }
          .section-boundary p {
            margin-bottom: 1rem !important;
            text-indent: 2.5em !important;
            line-height: 1.75 !important;
            text-align: justify !important;
            hyphens: auto !important;
            -webkit-hyphens: auto !important;
            -moz-hyphens: auto !important;
            word-spacing: -0.05em !important;
            color: hsl(var(--primary));
          }
          .section-boundary p:first-of-type,
          .section-boundary h1 + p,
          .section-boundary h2 + p,
          .section-boundary h3 + p {
            text-indent: 0 !important;
          }
          /* Citation/annotation/superscript styling */
          .prose sup,
          .prose a[href*="#note"],
          .prose a[href*="#fn"],
          .prose a[href*="footnote"],
          .prose a.footnote,
          .prose a.noteref,
          .prose a.annotation {
            vertical-align: super !important;
            font-size: 0.7em !important;
            line-height: 0 !important;
            color: #fff !important;
            text-decoration: none !important;
            position: relative !important;
            top: -0.3em !important;
          }
        </style>`;

        for (let i = 0; i < sections.length; i++) {
          const sectionContent = await GetSectionContent(i);
          const bodyContent = extractBodyContent(sectionContent);
          fullContent += `<div class="section-boundary" data-section="${i}">${bodyContent}</div>`;
        }

        setContent(fullContent);
      } catch (error) {
        alert('Error loading book: ' + error);
      }
    };

    loadBook();
  }, [book]);

  const { chapterPages, calculatePages: calcPages } = usePageCalculation({
    containerRef: paddedRef,
    contentRef,
    content,
    currentPage,
    totalPages,
    pageWidth,
  });

  // Calculate pages based on container and content dimensions
  const calculatePages = useCallback(() => {
    const result = calcPages();
    setPageWidth(result.newPageWidth);
    setTotalPages(result.newTotalPages);
    setCurrentPage(result.newCurrentPage);
  }, [calcPages]);

  // Set up ResizeObserver to handle window/container resizing
  useEffect(() => {
    if (!paddedRef.current || !content) return;

    const resizeObserver = new ResizeObserver(() => {
      // Use requestAnimationFrame to avoid layout thrashing
      requestAnimationFrame(calculatePages);
    });

    resizeObserver.observe(paddedRef.current);

    // Initial calculation
    requestAnimationFrame(calculatePages);

    return () => {
      resizeObserver.disconnect();
    };
  }, [content, calculatePages]);

  // Navigation handlers
  const handleNextPage = useCallback(() => {
    if (currentPage < totalPages - 1) {
      setCurrentPage(currentPage + 1);
    }
  }, [currentPage, totalPages]);

  const handlePreviousPage = useCallback(() => {
    if (currentPage > 0) {
      setCurrentPage(currentPage - 1);
    }
  }, [currentPage]);

  // Handle citation/footnote navigation
  const navigateToFootnote = useCallback((targetId: string) => {
    const targetElement = contentRef.current?.querySelector(`[id="${targetId}"]`);

    if (targetElement && contentRef.current && paddedRef.current && pageWidth > 0) {
      // Store current page before navigating
      setPreviousPage(currentPage);

      // Get the target element's position
      const targetRect = targetElement.getBoundingClientRect();
      const containerRect = paddedRef.current.getBoundingClientRect();

      // Calculate which page the target is on
      const relativeLeft = targetRect.left - containerRect.left + (currentPage * pageWidth);
      const targetPage = Math.floor(relativeLeft / pageWidth);

      // Navigate to that page
      if (targetPage >= 0 && targetPage < totalPages) {
        setCurrentPage(targetPage);
      }
    }
  }, [currentPage, pageWidth, totalPages]);

  // Attach click handlers to all citation links
  useEffect(() => {
    if (!contentRef.current) return;

    const citationLinks = contentRef.current.querySelectorAll<HTMLAnchorElement>(
      'a[href*="#"], sup a, a.footnote, a.noteref, a.annotation'
    );

    const handleCitationClick = (e: Event) => {
      e.preventDefault();
      const anchor = e.currentTarget as HTMLAnchorElement;
      const targetId = anchor.hash.substring(1);

      if (targetId) {
        navigateToFootnote(targetId);
      }
    };

    citationLinks.forEach(link => {
      link.addEventListener('click', handleCitationClick);
    });

    return () => {
      citationLinks.forEach(link => {
        link.removeEventListener('click', handleCitationClick);
      });
    };
  }, [content, navigateToFootnote]);

  const goToChapter = useCallback((chapterIndex: number) => {
    const pageNumber = chapterPages.get(chapterIndex);
    if (pageNumber !== undefined && pageNumber >= 0 && pageNumber < totalPages) {
      setCurrentPage(pageNumber);
      setIsTOCOpen(false);
    }
  }, [chapterPages, totalPages]);

  const transformTOCItems = useCallback((items: main.TOCItem[], chapterIndex = 0): any[] => {
    return items.map((item, index) => {
      const currentIndex = chapterIndex + index;
      // TODO: Fix page calculation - using placeholder for now
      const pageNumber = chapterPages.get(currentIndex) ?? currentIndex;

      return {
        label: item.label || 'Untitled',
        page: pageNumber + 1, // 1-based
        subitems: item.children && item.children.length > 0
          ? transformTOCItems(item.children, currentIndex)
          : [],
        originalIndex: currentIndex,
      };
    });
  }, [chapterPages]);

  const handleTOCClick = useCallback((index: number) => {
    goToChapter(index);
  }, [goToChapter]);

  return (
    <div className="h-screen flex flex-col bg-background">
      <header className="p-2 flex justify-between items-center group">
        <div className={cn('group group-hover:opacity-100 transition-opacity duration-200', isTOCOpen ? 'opacity-100' : 'opacity-0 hover:opacity-100')}>
          <Menu onOpenChange={setIsTOCOpen}>
            <MenuTrigger>
              <Button variant='ghost'>
                <List className='size-4 text-primary' />
              </Button>
            </MenuTrigger>
            <MenuPopup className="w-80 p-0">
              <TableContentsMenu
                items={transformTOCItems(toc)}
                onItemClick={handleTOCClick}
              />
            </MenuPopup>
          </Menu>
        </div>
        <div>
          <Label className='group text-muted-foreground group-hover:text-primary/80  transition-colors duration-200'>
            {book.title}
          </Label>
        </div>
        <div className={cn('group group-hover:opacity-100 transition-opacity duration-200', isTOCOpen ? 'opacity-100' : 'opacity-0 hover:opacity-100')}>
          <Button variant='ghost'>
            <List className='size-4 text-primary' />
          </Button>
        </div>
      </header>

      <div className="flex-1 flex overflow-hidden">
        <main className="flex-1 relative bg-background overflow-hidden">
          <Button
            variant="ghost"
            size='icon-sm'
            className="absolute left-4 top-1/2 -translate-y-1/2 z-50 flex items-center justify-center opacity-0 hover:opacity-100 transition-opacity  disabled:opacity-0"
            onClick={handlePreviousPage}
            disabled={currentPage === 0}
          >
            <ChevronLeft className="size-12 text-foreground" />
          </Button>

          <div ref={containerRef} className="h-full w-full overflow-hidden p-12">
            <div ref={paddedRef} className="h-full w-full overflow-hidden relative">
              <div
                ref={contentRef}
                className="prose prose-lg max-w-none font-medium"
                style={{
                  height: '100%',
                  columnWidth: pageWidth > 0 ? `${pageWidth}px` : undefined,
                  columnGap: 0,
                  columnFill: 'auto',
                  transition: 'transform 300ms ease-in-out',
                  transform: pageWidth > 0 ? `translateX(-${currentPage * pageWidth}px)` : 'translateX(0)',
                }}
                dangerouslySetInnerHTML={{ __html: content }}
              />
            </div>
          </div>

          <Button
            variant="ghost"
            size='icon-sm'
            className="absolute right-4 top-1/2 -translate-y-1/2 z-50 opacity-0 hover:opacity-100 transition-opacity"
            onClick={handleNextPage}
            disabled={currentPage >= totalPages - 1}
          >
            <ChevronRight className="size-12 text-foreground" />
          </Button>

          <div className="absolute bottom-6 left-1/2 -translate-x-1/2 text-muted-foreground text-xs font-medium pointer-events-none">
            {currentPage + 1} of {totalPages}
          </div>
        </main>
      </div>
    </div>
  );
}
