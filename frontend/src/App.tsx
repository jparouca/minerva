import { useState, useEffect, useRef, useCallback } from 'react';
import {
  SelectBook,
  OpenBook,
  GetTOC,
  GetSectionContent,
  GetSections,
} from "../wailsjs/go/main/App";
import { main } from "../wailsjs/go/models";

function App() {
  const [bookInfo, setBookInfo] = useState<main.BookInfo | null>(null);
  const [toc, setTOC] = useState<main.TOCItem[]>([]);
  const [content, setContent] = useState<string>('');
  const [showTOC, setShowTOC] = useState<boolean>(false);
  const [loading, setLoading] = useState<boolean>(false);
  const [currentPage, setCurrentPage] = useState<number>(0);
  const [totalPages, setTotalPages] = useState<number>(1);
  const [pageWidth, setPageWidth] = useState<number>(0);

  const containerRef = useRef<HTMLDivElement>(null);
  const paddedRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);

  // Calculate pages based on container and content dimensions
  const calculatePages = useCallback(() => {
    if (!paddedRef.current || !contentRef.current || !content) return;

    const containerWidth = paddedRef.current.clientWidth;
    const containerHeight = paddedRef.current.clientHeight;

    // Force a reflow to get accurate scrollWidth after column layout
    const contentWidth = contentRef.current.scrollWidth;
    const newTotalPages = Math.max(1, Math.floor(contentWidth / containerWidth));

    // Preserve reading position when recalculating
    const currentScrollRatio = pageWidth > 0 ? currentPage / totalPages : 0;
    const newPage = Math.min(
      Math.floor(currentScrollRatio * newTotalPages),
      newTotalPages - 1
    );

    setPageWidth(containerWidth);
    setTotalPages(newTotalPages);
    setCurrentPage(Math.max(0, newPage));
  }, [content, currentPage, totalPages, pageWidth]);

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

  const handleNextPage = () => {
    if (currentPage < totalPages - 1) {
      setCurrentPage(currentPage + 1);
    }
  };

  const handlePreviousPage = () => {
    if (currentPage > 0) {
      setCurrentPage(currentPage - 1);
    }
  };

  // Helper function to extract body content from HTML
  const extractBodyContent = (html: string): string => {
    const parser = new DOMParser();
    const doc = parser.parseFromString(html, 'text/html');
    const body = doc.body;
    return body ? body.innerHTML : html;
  };

  const handleSelectBook = async () => {
    try {
      setLoading(true);
      const filePath = await SelectBook();

      if (filePath) {
        const info = await OpenBook(filePath);
        setBookInfo(info);

        const tocData = await GetTOC();
        setTOC(tocData || []);

        // Load ALL sections and concatenate them
        const sections = await GetSections();
        let fullContent = '';

        for (let i = 0; i < sections.length; i++) {
          const sectionContent = await GetSectionContent(i);
          // Extract only the body content, stripping <html>, <head>, etc.
          const bodyContent = extractBodyContent(sectionContent);
          fullContent += `<div class="section-boundary" data-section="${i}">${bodyContent}</div>`;
        }

        setContent(fullContent);
      }
    } catch (error) {
      alert('Error opening book: ' + error);
    } finally {
      setLoading(false);
    }
  };

  const handleTOCClick = async (index: number) => {
    // TODO: Scroll to the section within the full content
    // For now, just close the TOC
    setShowTOC(false);
  };

  const renderTOCItems = (items: main.TOCItem[], depth: number = 0) => {
    return items.map((item, index) => (
      <div key={index} style={{ marginLeft: `${depth * 20}px` }}>
        <button
          className="w-full text-left px-3 py-2 text-gray-700 text-sm rounded-md hover:bg-gray-100 hover:text-purple-600 transition-colors"
          onClick={() => handleTOCClick(index)}
        >
          {item.label || 'Untitled'}
        </button>
        {item.children && item.children.length > 0 && renderTOCItems(item.children, depth + 1)}
      </div>
    ));
  };

  if (!bookInfo) {
    return (
      <div className="h-screen flex items-center justify-center bg-gradient-to-br from-purple-600 to-purple-900">
        <div className="text-center text-white p-12 bg-white/10 rounded-3xl backdrop-blur-lg">
          <h1 className="text-5xl mb-4">📚 EPUB Reader</h1>
          <p className="text-xl mb-8 opacity-90">Select an EPUB file to start reading</p>
          <button
            className="px-6 py-3 bg-gradient-to-r from-purple-600 to-purple-800 text-white rounded-lg font-medium shadow-lg hover:shadow-xl transform hover:-translate-y-0.5 transition-all"
            onClick={handleSelectBook}
          >
            {loading ? 'Loading...' : 'Select Book'}
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="h-screen flex flex-col bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 px-8 py-6 flex justify-between items-center shadow-sm">
        <div>
          <h1 className="text-2xl text-gray-800 font-semibold">{bookInfo.title || 'Untitled'}</h1>
          <p className="text-gray-500 text-sm">{bookInfo.authors || 'Unknown Author'}</p>
        </div>
        <div className="flex gap-3">
          <button
            className="px-4 py-2 bg-white text-purple-600 border-2 border-purple-600 rounded-lg font-medium hover:bg-purple-600 hover:text-white transition-colors"
            onClick={() => setShowTOC(!showTOC)}
          >
            {showTOC ? 'Hide TOC' : 'Show TOC'}
          </button>
          <button
            className="px-4 py-2 bg-white text-purple-600 border-2 border-purple-600 rounded-lg font-medium hover:bg-purple-600 hover:text-white transition-colors"
            onClick={handleSelectBook}
          >
            Open Another Book
          </button>
        </div>
      </header>

      {/* Main Content */}
      <div className="flex-1 flex overflow-hidden">
        {/* Table of Contents Sidebar */}
        {showTOC && (
          <aside className="w-80 bg-white border-r border-gray-200 overflow-y-auto p-6">
            <h2 className="text-xl text-gray-800 font-semibold mb-4 pb-3 border-b-2 border-purple-600">
              Table of Contents
            </h2>
            <div className="flex flex-col gap-1">
              {toc.length > 0 ? renderTOCItems(toc) : <p className="text-gray-500">No table of contents available</p>}
            </div>
          </aside>
        )}

        {/* Reader */}
        <main className="flex-1 relative bg-white overflow-hidden">
          {/* Navigation - Left */}
          <button
            className="absolute left-0 top-0 bottom-0 w-20 z-10 flex items-center justify-center opacity-0 hover:opacity-100 transition-opacity disabled:opacity-0 disabled:cursor-not-allowed bg-gradient-to-r from-black/5 to-transparent"
            onClick={handlePreviousPage}
            disabled={currentPage === 0}
            aria-label="Previous page"
          >
            <span className="text-6xl font-light text-black/60 select-none">‹</span>
          </button>

          {/* Page Container */}
          <div ref={containerRef} className="h-full w-full overflow-hidden p-12">
            <div ref={paddedRef} className="h-full w-full overflow-hidden relative">
              <div
                ref={contentRef}
                className="!text-gray-900 prose prose-lg max-w-none [&_*]:!text-gray-900"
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

          {/* Navigation - Right */}
          <button
            className="absolute right-0 top-0 bottom-0 w-20 z-10 flex items-center justify-center opacity-0 hover:opacity-100 transition-opacity disabled:opacity-0 disabled:cursor-not-allowed bg-gradient-to-l from-black/5 to-transparent"
            onClick={handleNextPage}
            disabled={currentPage >= totalPages - 1}
            aria-label="Next page"
          >
            <span className="text-6xl font-light text-black/60 select-none">›</span>
          </button>

          {/* Page indicator */}
          <div className="absolute bottom-6 left-1/2 -translate-x-1/2 text-gray-500 text-sm font-medium bg-white/90 px-4 py-2 rounded-full shadow-md pointer-events-none">
            Page {currentPage + 1} of {totalPages}
          </div>
        </main>
      </div>
    </div>
  );
}

export default App;
