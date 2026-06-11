// types/index.ts

export interface Category {
    id: string;
    name: string;
    parent_id?: string; // Valinnainen, jos kategorialla ei ole yläkategoriaa
}

export interface ProductImage {
    id: string;
    url: string;
    is_main: boolean;
}

export interface Product {
    id: string;
    name: string;
    description: string;
    price: string; // Note: The backend sends price as a string to prevent rounding issues
    stock_qty: number;
    category_id?: string;
    brand: string;
    attributes: Record<string, unknown>; // Flexible JSONB attributes
    
    // Weight and dimensions in metric units (kilograms and centimeters)
    weight_metric?: number; // Weight in kilograms
    width_metric?: number;  // Width in centimeters
    height_metric?: number; // Height in centimeters
    depth_metric?: number;  // Depth in centimeters

    // Weight and dimensions in imperial units (pounds and inches)
    weight_imperial?: number; // Weight in pounds
    width_imperial?: number;  // Width in inches
    height_imperial?: number; // Height in inches
    depth_imperial?: number;  // Depth in inches

    // Average customer rating score (from 1 to 5)
    avg_rating: number;

    images: ProductImage[];
    created_at: string;
    updated_at: string;
}

export interface User {
    id: string;
    email: string;
    role: string;
    totp_enabled?: boolean;
    first_name?: string;
    last_name?: string;
}