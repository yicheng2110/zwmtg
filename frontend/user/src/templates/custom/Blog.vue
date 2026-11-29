<template>
  <div class="min-h-screen bg-background pb-16 pt-24 text-foreground">
    <div class="container mx-auto px-4">
      <div class="mb-6 flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
        <div>
          <h1 class="text-[28px] font-bold tracking-tight">{{ t('nav.blog') }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('blog.subtitle') }}</p>
        </div>
        <label class="flex h-11 w-full items-center gap-2 rounded-full bg-card px-4 theme-float focus-within:outline-2 focus-within:outline-primary sm:w-80">
          <Search class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <input
            v-model="searchKeyword"
            type="text"
            :placeholder="t('blog.searchPlaceholder')"
            :aria-label="t('blog.searchPlaceholder')"
            class="min-w-0 flex-1 border-none bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground"
          />
          <button
            v-if="searchKeyword"
            type="button"
            class="-mr-2 flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            :aria-label="t('blog.searchClear')"
            @click="searchKeyword = ''"
          >
            <X class="h-4 w-4" />
          </button>
        </label>
      </div>

      <div v-if="loading" class="space-y-2" aria-hidden="true">
        <div v-for="i in 6" :key="i" class="h-14 rounded-2xl theme-skeleton"></div>
      </div>

      <div v-else-if="posts.length > 0">
        <ul class="divide-y divide-border overflow-hidden rounded-[22px] border border-border bg-card">
          <li v-for="post in posts" :key="post.id">
            <router-link
              :to="`/blog/${post.slug}`"
              class="flex items-center gap-3 px-5 py-4 text-[15px] font-semibold leading-snug text-foreground transition-colors hover:bg-secondary focus-visible:outline-2 focus-visible:outline-offset-[-4px] focus-visible:outline-primary"
            >
              <span class="min-w-0 flex-1 line-clamp-2">{{ getLocalizedText(post.title) }}</span>
              <ChevronRight class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            </router-link>
          </li>
        </ul>

        <PaginationNav
          :current-page="currentPage"
          :total-pages="totalPages"
          @change-page="changePage"
        />
      </div>

      <EmptyState v-else size="lg" :title="searchKeyword.trim() ? t('blog.noResults') : t('blog.empty')">
        <template #icon>
          <BookOpen class="h-16 w-16 text-muted-foreground opacity-70" :stroke-width="1.5" />
        </template>
      </EmptyState>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { BookOpen, ChevronRight, Search, X } from 'lucide-vue-next'
import EmptyState from '../../components/EmptyState.vue'
import PaginationNav from '../../components/PaginationNav.vue'
import { usePostList } from '../../composables/usePostList'

const { t } = useI18n()

const {
  loading, posts, currentPage, totalPages, searchKeyword,
  getLocalizedText, changePage,
} = usePostList('blog', { title: () => t('nav.blog'), canonicalPath: '/blog' })
</script>
