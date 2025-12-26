import { Button } from './ui/button';

interface HomeProps {
  loading: boolean;
  onSelect: () => void;
}

export function Home({ loading, onSelect }: HomeProps) {
  return (
    <div className="h-screen flex items-center justify-center bg-gradient-to-br from-purple-600 to-purple-900">
      <Button
        className="px-6 py-3 bg-gradient-to-r from-purple-600 to-purple-800 text-white rounded-lg font-medium shadow-lg hover:shadow-xl transform hover:-translate-y-0.5 transition-all"
        onClick={onSelect}
      >
        {loading ? 'Loading...' : 'Select Book'}
      </Button>
    </div>
  );
}
