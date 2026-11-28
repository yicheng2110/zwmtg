import { api } from './client'
import type { ProductListSort } from '../utils/productListSort'

export interface ProductListParams {
    page?: number
    page_size?: number
    category_id?: number
    search?: string
    sort?: ProductListSort
}

export const productAPI = {
    list: (params?: ProductListParams) => api.get('/public/products', { params }),
    detail: (slug: string) => api.get(`/public/products/${slug}`),
}

export const postAPI = {
    list: (params?: any) => api.get('/public/posts', { params }),
    detail: (slug: string) => api.get(`/public/posts/${slug}`),
}

export const bannerAPI = {
    list: (params?: any) => api.get('/public/banners', { params }),
}

export const categoryAPI = {
    list: (params?: any) => api.get('/public/categories', { params }),
}

export const memberLevelAPI = {
    list: () => api.get('/public/member-levels'),
}
