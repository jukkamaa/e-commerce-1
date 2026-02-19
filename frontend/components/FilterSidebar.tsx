'use client';

/**
 * FilterSidebar allows users to refine product results.
 * It uses Next.js navigation hooks to update URL search parameters.
 */
import { useRouter, useSearchParams, usePathname } from 'next/navigation';
import { useEffect, useState, Suspense } from 'react';
import { Category } from '@/types';

interface FilterSidebarProps {
  categories: Category[];
}

function FilterSidebarContent({ categories }: FilterSidebarProps) {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  // Local state for price inputs to avoid unnecessary URL updates while typing
  const [minPrice, setMinPrice] = useState(searchParams.get('min_price') || '');
  const [maxPrice, setMaxPrice] = useState(searchParams.get('max_price') || '');

  // Helper to update the URL search params
  const updateFilters = (key: string, value: string) => {
    const params = new URLSearchParams(searchParams.toString());
    if (value) {
      params.set(key, value);
    } else {
      params.delete(key);
    }
    // Pushing the new URL triggers the Server Component page to re-fetch data
    router.push(`${pathname}?${params.toString()}`);
  };

  return (
    <div className="w-64 flex-shrink-0 hidden lg:block space-y-8">
      {/* Categories Filter */}
      <div>
        <h3 className="text-sm font-bold text-gray-900 uppercase tracking-wider">Categories</h3>
        <ul className="mt-4 space-y-2">
          <li>
            <button
              onClick={() => updateFilters('category_id', '')}
              className={`text-sm ${!searchParams.get('category_id') ? 'text-blue-600 font-bold' : 'text-gray-600'}`}
            >
              All Categories
            </button>
          </li>
          {categories.map((cat) => (
            <li key={cat.id}>
              <button
                onClick={() => updateFilters('category_id', cat.id)}
                className={`text-sm ${searchParams.get('category_id') === cat.id ? 'text-blue-600 font-bold' : 'text-gray-600'}`}
              >
                {cat.name}
              </button>
            </li>
          ))}
        </ul>
      </div>

      {/* Price Range Filter */}
      <div>
        <h3 className="text-sm font-bold text-gray-900 uppercase tracking-wider">Price Range</h3>
        <div className="mt-4 flex items-center space-x-2">
          <input
            type="number"
            placeholder="Min"
            value={minPrice}
            onChange={(e) => setMinPrice(e.target.value)}
            onBlur={() => updateFilters('min_price', minPrice)}
            className="w-full border p-2 text-sm rounded"
          />
          <span className="text-gray-500">-</span>
          <input
            type="number"
            placeholder="Max"
            value={maxPrice}
            onChange={(e) => setMaxPrice(e.target.value)}
            onBlur={() => updateFilters('max_price', maxPrice)}
            className="w-full border p-2 text-sm rounded"
          />
        </div>
      </div>
    </div>
  );
}

export default function FilterSidebar(props: FilterSidebarProps) {
  return (
    <Suspense fallback={<div className="w-64 animate-pulse bg-gray-100 h-96" />}>
      <FilterSidebarContent {...props} />
    </Suspense>
  );
}