"use client";

/**
 * Navbar component provides the primary navigation for the store.
 * It is now a Client Component to access the AuthContext state.
 */
import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import api from '@/lib/api'; // Using the Axios instance for client-side calls
import { Category } from '@/types';
import { useAuth } from '@/context/AuthContext';
import SearchBar from './SearchBar';

export default function Navbar() {
    const { user, logout, isLoading } = useAuth();
    const [categories, setCategories] = useState<Category[]>([]);
    const router = useRouter();

    // Fetch categories on mount
    useEffect(() => {
        const fetchCategories = async () => {
            try {
                // Using the api (Axios) instance to benefit from interceptors
                const res = await api.get('/categories');
                // Backend returns items in a wrapper object
                setCategories(res.data.items || []);
            } catch (error) {
                console.error("Failed to fetch categories:", error);
            }
        };
        fetchCategories();
    }, []);

    const handleLogout = async () => {
        await logout();
        router.push('/'); // Redirect to home after logout
    };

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
                        {categories.map((category) => (
                            <Link
                                key={category.id}
                                href={`/products?category_id=${category.id}`}
                                className="text-gray-500 hover:text-gray-900 inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-blue-500 text-sm font-medium"
                            >
                                {category.name}
                            </Link>
                        ))}
                    </div>

                    {/* User Actions (Auth / Cart) */}
                    <div className="flex items-center space-x-4">
                        {isLoading ? (
                            // Show a simple loading indicator while checking auth state
                            <span className="text-sm text-gray-400">...</span>
                        ) : user ? (
                            // Show user greeting and logout button if authenticated
                            <div className="flex items-center space-x-3">
                                <Link href="/account" className="text-sm font-medium text-gray-755 hover:text-blue-650 transition-colors">
                                    Hi, {user.email ? user.email.split('@')[0] : 'User'}
                                </Link>
                                <span className="text-gray-300 text-xs">|</span>
                                <Link href="/account" className="text-sm font-medium text-gray-500 hover:text-blue-600 transition-colors">
                                    Account
                                </Link>
                                <span className="text-gray-300 text-xs">|</span>
                                <button
                                    onClick={handleLogout}
                                    className="text-sm font-medium text-red-600 hover:text-red-500 cursor-pointer"
                                >
                                    Logout
                                </button>
                            </div>
                        ) : (
                            // Show Sign in link if not authenticated
                            <Link href="/login" className="text-sm font-medium text-gray-700 hover:text-blue-600">
                                Sign in
                            </Link>
                        )}

                        <div className="relative">
                            {/* Shopping Cart icon placeholder */}
                            <span className="p-2 text-gray-400 hover:text-gray-500 cursor-pointer">
                                🛒
                            </span>
                        </div>
                    </div>

                </div>
            </div>
        </nav>
    );
}