import { forwardRef } from 'react';

interface PageProps {
  content: string;
  pageNumber: number;
  className?: string;
}

export const Page = forwardRef<HTMLDivElement, PageProps>(
  ({ content, pageNumber, className = '' }, ref) => {
    return (
      <div
        ref={ref}
        className={`h-full w-full overflow-hidden ${className}`}
        data-page={pageNumber}
      >
        <div
          className="h-full px-8 py-12 !text-gray-900 text-lg leading-relaxed [&_*]:!text-gray-900 [&_p]:mb-5 [&_h1]:text-3xl [&_h1]:font-bold [&_h1]:mt-8 [&_h1]:mb-4 [&_h2]:text-2xl [&_h2]:font-bold [&_h2]:mt-6 [&_h2]:mb-3 [&_h3]:text-xl [&_h3]:font-semibold [&_h3]:mt-4 [&_h3]:mb-2 [&_img]:max-w-full [&_img]:h-auto [&_img]:my-8"
          dangerouslySetInnerHTML={{ __html: content }}
        />
      </div>
    );
  }
);

Page.displayName = 'Page';
