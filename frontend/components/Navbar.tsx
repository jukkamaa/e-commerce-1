"use client";

/**
 * Navbar component.
 * It provides the primary navigation for the store, including search,
 * categories, and user authentication states.
 */
import Link from 'next/link';
import { useState, useEffect } from 'react';
import api from '@/lib/api'; // Use the Axios instance for client-side calls
import { Category } from '@/types';
import SearchBar from './SearchBar';
import { useAuth } from '@/context/AuthContext';

export default function Navbar() {
    const { user, logout, isLoading: authLoading } = useAuth();
    const [categories, setCategories] = useState<Category[]>([]);
    const [categoriesLoading, setCategoriesLoading] = useState(true);

    // Fetch categories on the client side since this is now a Client Component
    useEffect(() => {
        const fetchCategories = async () => {
            try {
                // Axios 'api' instance handles the /api/v1 prefix and credentials
                const res = await api.get('/categories');
                setCategories(res.data.items || []);
            } catch (error) {
                console.error("Failed to fetch categories:", error);
            } finally {
                setCategoriesLoading(false);
            }
        };

        fetchCategories();
    }, []);

    return (
        <nav className="bg-white border-b border-gray-200 sticky top-0 z-50">
            <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
                <div className="flex justify-between h-16 items-center">
                    
                    {/* Logo / Home link */}
                    <div className="flex-shrink-0 flex items-center">
                        <Link href="/" className="text-2xl font-bold text-blue-600">
                            E-SHOP
                        </Link>
                    </div>

                    {/* Search Bar in the middle */}
                    <div className="flex-1 max-w-md mx-8 hidden md:block">
                        <SearchBar />
                    </div>

                    {/* Desktop Category Links */}
                    <div className="hidden sm:ml-6 sm:flex sm:space-x-8">
                        <Link
                            href="/products"
                            className="text-gray-900 inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-blue-500 text-sm font-medium"
                        >
                            All Products
                        </Link>
                        
                        {!categoriesLoading && categories.map((category) => (
                            <Link
                                key={category.id}
                                href={`/products?category_id=${category.id}`}
                                className="text-gray-500 hover:text-gray-900 inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-blue-500 text-sm font-medium"
                            >
                                {category.name}
                            </Link>
                        ))}
                    </div>

                    {/* User Actions (Login/User Profile/Cart) */}
                    <div className="flex items-center space-x-4">
                        {authLoading ? (
                            <div className="h-4 w-12 bg-gray-200 animate-pulse rounded"></div>
                        ) : user ? (
                            <div className="flex items-center space-x-4">
                                <span className="text-sm font-medium text-gray-700">
                                    Hi, {user.email.split('@')[0]}
                                </span>
                                <button 
                                    onClick={logout}
                                    className="text-sm font-medium text-red-600 hover:text-red-500"
                                >
                                    Logout
                                </button>
                            </div>
                        ) : (
                            <Link href="/login" className="text-sm font-medium text-gray-700 hover:text-blue-600">
                                Sign in
                            </Link>
                        )}

                        {/* Cart Icon */}
                        <div className="relative">
                            <Link href="/cart" className="p-2 text-gray-400 hover:text-gray-500">
                                🛒
                            </Link>
                        </div>
                    </div>
                </div>
            </div>
        </nav>
    );
}