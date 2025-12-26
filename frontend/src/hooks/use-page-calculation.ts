import { useState, useCallback } from 'react';

interface UsePageCalculationProps {
  containerRef: React.RefObject<HTMLDivElement>;
  contentRef: React.RefObject<HTMLDivElement>;
  content: string;
  currentPage: number;
  totalPages: number;
  pageWidth: number;
}

export const usePageCalculation = ({
  containerRef,
  contentRef,
  content,
  currentPage,
  totalPages,
  pageWidth,
}: UsePageCalculationProps) => {
  const [chapterPages, setChapterPages] = useState<Map<number, number>>(new Map());

  const calculateChapterPages = useCallback(() => {
    if (!contentRef.current || !pageWidth || pageWidth === 0) return new Map();

    const sectionBoundaries = contentRef.current.querySelectorAll('.section-boundary');
    const newChapterPages = new Map<number, number>();

    sectionBoundaries.forEach((section) => {
      const sectionIndex = parseInt(section.getAttribute('data-section') || '0', 10);
      const rect = section.getBoundingClientRect();
      const containerRect = contentRef.current!.getBoundingClientRect();

      const offsetX = rect.left - containerRect.left;
      const pageNumber = Math.floor(Math.abs(offsetX) / pageWidth);

      newChapterPages.set(sectionIndex, pageNumber);
    });

    setChapterPages(newChapterPages);
    return newChapterPages;
  }, [contentRef, pageWidth]);

  const calculatePages = useCallback(() => {
    if (!containerRef.current || !contentRef.current || !content) {
      return { newPageWidth: 0, newTotalPages: 1, newCurrentPage: 0 };
    }

    const containerWidth = containerRef.current.clientWidth;
    const contentWidth = contentRef.current.scrollWidth;
    const newTotalPages = Math.max(1, Math.floor(contentWidth / containerWidth));

    const currentScrollRatio = pageWidth > 0 ? currentPage / totalPages : 0;
    const newCurrentPage = Math.min(
      Math.floor(currentScrollRatio * newTotalPages),
      newTotalPages - 1
    );

    // Calculate chapter pages after layout settles
    requestAnimationFrame(() => {
      calculateChapterPages();
    });

    return {
      newPageWidth: containerWidth,
      newTotalPages,
      newCurrentPage: Math.max(0, newCurrentPage),
    };
  }, [containerRef, contentRef, content, currentPage, totalPages, pageWidth, calculateChapterPages]);

  return {
    chapterPages,
    calculatePages,
    calculateChapterPages,
  };
};
