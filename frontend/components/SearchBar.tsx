'use client';

import { usePathname, useRouter, useSearchParams } from 'next/navigation';
import { useState, useEffect, Suspense, useRef } from 'react';

function SearchInput() {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState(searchParams.get('q') || '');
  const isInitialMount = useRef(true);
  const searchParamsString = searchParams.toString();

  // Debounce-logiikka: Päivitetään URL vasta kun käyttäjä lopettaa kirjoittamisen
  useEffect(() => {
    if (isInitialMount.current) {
      isInitialMount.current = false;
      return;
    }

    const delayDebounceFn = setTimeout(() => {
      // Skip auto-navigation from non-catalog routes when query is empty.
      if (!query && pathname !== '/products') {
        return;
      }

      const params = new URLSearchParams(searchParamsString);
      if (query) {
        params.set('q', query);
      } else {
        params.delete('q');
      }

      // Ohjataan tuotesivulle hakutulosten kera
      const nextQuery = params.toString();
      const target = nextQuery ? `/products?${nextQuery}` : '/products';
      router.push(target);
    }, 400); // 400ms viive

    return () => clearTimeout(delayDebounceFn);
  }, [query, router, pathname, searchParamsString]);

  return (
    <div className="relative w-full max-w-lg">
      <div className="absolute inset-y-0 left-0 flex items-center pl-3 pointer-events-none">
        <span className="text-gray-400">🔍</span>
      </div>
      <input
        type="text"
        className="block w-full p-2 pl-10 text-sm text-gray-900 border border-gray-300 rounded-lg bg-gray-50 focus:ring-blue-500 focus:border-blue-500"
        placeholder="Search products, brands..."
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
    </div>
  );
}

export default function SearchBar() {
  return (
    <Suspense fallback={<div className="w-full max-w-lg h-10 bg-gray-100 rounded-lg animate-pulse" />}>
      <SearchInput />
    </Suspense>
  );
}