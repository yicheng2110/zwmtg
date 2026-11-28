<template>
  <select
    :value="modelValue"
    :aria-label="t('products.sort.label')"
    class="h-9 max-w-full rounded-lg border bg-card px-2.5 text-sm text-foreground focus-visible:outline-2 focus-visible:outline-primary"
    @change="updateSort"
  >
    <option value="">{{ t('products.sort.default') }}</option>
    <option v-for="option in productListSortOptions" :key="option" :value="option">
      {{ t(`products.sort.${option}`) }}
    </option>
  </select>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { normalizeProductListSort, productListSortOptions, type ProductListSort } from '../utils/productListSort'

defineProps<{ modelValue: ProductListSort }>()
const emit = defineEmits<{ 'update:modelValue': [value: ProductListSort] }>()
const { t } = useI18n()

const updateSort = (event: Event) => {
  emit('update:modelValue', normalizeProductListSort((event.target as HTMLSelectElement).value))
}
</script>
