<template>
  <div class="pb-16 pt-8">
    <ProductCatalog
      home-route-name="products"
      :layout="isListMode ? 'list' : 'grid'"
      @category-name="seoCategoryName = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import ProductCatalog from '../../components/ProductCatalog.vue'
import { usePageSeo } from '../../composables/usePageSeo'
import { useAppStore } from '../../stores/app'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()

const isListMode = computed(() => appStore.config?.template_mode === 'list')

const seoCategoryName = ref('')
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') {
      return seoCategoryName.value || t('nav.products')
    }
    return t('nav.products')
  },
})
</script>
