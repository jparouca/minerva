import { useState } from 'react';
import { SelectBook, OpenBook } from "../wailsjs/go/main/App";
import { main } from "../wailsjs/go/models";
import { Home } from './components/home';
import { Reader } from './components/reader';

function App() {
  const [book, setBook] = useState<main.BookInfo | null>(null);
  const [loading, setLoading] = useState<boolean>(false);

  const handleSelectBook = async () => {
    try {
      setLoading(true);
      const filePath = await SelectBook();

      if (filePath) {
        const info = await OpenBook(filePath);
        setBook(info);
      }
    } catch (error) {
      alert('Error opening book: ' + error);
    } finally {
      setLoading(false);
    }
  };

  if (!book) {
    return <Home loading={loading} onSelect={handleSelectBook} />;
  }

  return <Reader book={book} />;
}

export default App;
