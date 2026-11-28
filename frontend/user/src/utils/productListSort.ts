export const productListSortOptions = ['price_asc', 'price_desc', 'stock_asc', 'stock_desc'] as const

export type ProductListSort = '' | (typeof productListSortOptions)[number]

export const normalizeProductListSort = (value: unknown): ProductListSort =>
  productListSortOptions.find((option) => option === value) ?? ''
