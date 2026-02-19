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
    price: string; // Huom: Backend lähettää hinnan merkkijonona
    stock_qty: number;
    category_id?: string;
    brand: string;
    attributes: Record<string, unknown>; // JSONB-kenttä
    images: ProductImage[];
    created_at: string;
    updated_at: string;
}

export interface User {
    id: string;
    email: string;
    first_name: string;
    last_name: string;
}