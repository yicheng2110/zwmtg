<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'
import { Dialog, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import type { LocalizedText } from '@/api/types'

const props = defineProps<{ modelValue: boolean; submitting: boolean }>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  save: [description: LocalizedText]
}>()

const { t } = useI18n()
const currentLang = ref('zh-CN')
const description = reactive<LocalizedText>({ 'zh-CN': '', 'zh-TW': '', 'en-US': '' })
const languages = computed(() => [
  { code: 'zh-CN', label: t('admin.common.lang.zhCN') },
  { code: 'zh-TW', label: t('admin.common.lang.zhTW') },
  { code: 'en-US', label: t('admin.common.lang.enUS') },
])

watch(() => props.modelValue, (open) => {
  if (!open) return
  currentLang.value = 'zh-CN'
  description['zh-CN'] = ''
  description['zh-TW'] = ''
  description['en-US'] = ''
})

const save = () => emit('save', { ...description })
</script>

<template>
  <Dialog :open="modelValue" @update:open="emit('update:modelValue', $event)">
    <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-2xl p-4 sm:p-6">
      <DialogHeader>
        <DialogTitle>{{ t('admin.products.batch.editDescription') }}</DialogTitle>
      </DialogHeader>
      <div class="flex flex-wrap gap-2 border-b border-border">
        <Button
          v-for="language in languages"
          :key="language.code"
          type="button"
          size="sm"
          :variant="currentLang === language.code ? 'default' : 'ghost'"
          @click="currentLang = language.code"
        >{{ language.label }}</Button>
      </div>
      <Textarea
        v-model="description[currentLang]"
        rows="5"
        :placeholder="t('admin.products.form.descriptionPlaceholder')"
      />
      <DialogFooter>
        <Button variant="outline" :disabled="submitting" @click="emit('update:modelValue', false)">{{ t('admin.common.cancel') }}</Button>
        <Button :disabled="submitting" @click="save">{{ submitting ? t('admin.common.submitting') : t('admin.common.save') }}</Button>
      </DialogFooter>
    </DialogScrollContent>
  </Dialog>
</template>
