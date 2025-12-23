import { forwardRef } from 'react';

interface PagesProps {
  content: string;
  currentPage: number;
  isTwoPageMode: boolean;
  className?: string;
}

export const Pages = forwardRef<HTMLDivElement, PagesProps>(
  ({ content, currentPage, isTwoPageMode, className = '' }, ref) => {
    return (
      <div
        className={`flex-1 flex justify-center items-center overflow-hidden p-8 ${
          isTwoPageMode ? 'max-w-[1600px]' : 'max-w-[900px]'
        } mx-auto ${className}`}
      >
        <div
          ref={ref}
          className={`w-full h-full overflow-hidden px-12 text-lg leading-relaxed transition-transform duration-300 ${
            isTwoPageMode ? 'columns-2 gap-16' : 'columns-1'
          }`}
          style={{
            transform: `translateX(-${currentPage * (isTwoPageMode ? 200 : 100)}%)`,
          }}
        >
          <p className="text-red-500 text-2xl font-bold mb-4">
            TEST TEXT - If you see this, styling works!
          </p>
          <div
            className="!text-gray-900 [&_*]:!text-gray-900 [&_p]:mb-5 [&_h1]:text-3xl [&_h1]:font-bold [&_h1]:mt-8 [&_h1]:mb-4 [&_h2]:text-2xl [&_h2]:font-bold [&_h2]:mt-6 [&_h2]:mb-3 [&_h3]:text-xl [&_h3]:font-semibold [&_h3]:mt-4 [&_h3]:mb-2 [&_img]:max-w-full [&_img]:h-auto [&_img]:my-8"
            dangerouslySetInnerHTML={{ __html: content }}
          />
        </div>
      </div>
    );
  }
);

Pages.displayName = 'Pages';
