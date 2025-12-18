<script setup lang="ts">
import { ref, watch } from 'vue'
import { usePageStore } from '../../stores/page'
import { Search, FileText, X, Clock } from 'lucide-vue-next'
import { debounce } from 'lodash-es'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits(['close'])

const pageStore = usePageStore()
const query = ref('')
const selectedIndex = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)

const handleSearch = debounce(() => {
  pageStore.searchPages(query.value)
  selectedIndex.value = 0
}, 200)

watch(query, handleSearch)

watch(() => props.show, (newVal) => {
  if (newVal) {
    query.value = ''
    pageStore.searchResults = []
    setTimeout(() => {
      inputRef.value?.focus()
    }, 50)
  }
})

const handleSelect = (id: string) => {
  pageStore.selectPage(id)
  emit('close')
}

const onKeyDown = (e: KeyboardEvent) => {
  const len = pageStore.searchResults.length || 1
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    selectedIndex.value = (selectedIndex.value + 1) % len
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    selectedIndex.value = (selectedIndex.value - 1 + len) % len
  } else if (e.key === 'Enter') {
    e.preventDefault()
    if (pageStore.searchResults[selectedIndex.value]) {
      handleSelect(pageStore.searchResults[selectedIndex.value].id)
    }
  } else if (e.key === 'Escape') {
    emit('close')
  }
}

const formatDate = (date: string) => {
  const d = new Date(date)
  const now = new Date()
  const diff = now.getTime() - d.getTime()
  const days = Math.floor(diff / (1000 * 60 * 60 * 24))
  
  if (days === 0) return 'Today'
  if (days === 1) return 'Yesterday'
  if (days < 7) return `${days} days ago`
  return d.toLocaleDateString()
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="show" class="modal-overlay" @click.self="emit('close')">
        <div class="search-modal">
          <!-- Search Input -->
          <div class="search-header">
            <Search :size="20" class="search-icon" />
            <input 
              ref="inputRef"
              v-model="query"
              placeholder="Search pages..."
              class="search-input"
              @keydown="onKeyDown"
            />
            <button class="close-btn" @click="emit('close')">
              <X :size="16" />
            </button>
          </div>

          <!-- Results -->
          <div class="search-results">
            <div v-if="!query && !pageStore.searchResults.length" class="search-hint">
              <Search :size="32" class="hint-icon" />
              <p>Type to search across all your pages</p>
            </div>
            
            <div v-else-if="query && !pageStore.searchResults.length" class="no-results">
              <p>No results for "<strong>{{ query }}</strong>"</p>
              <span>Try searching for something else</span>
            </div>
            
            <template v-else>
              <div 
                v-for="(page, index) in pageStore.searchResults" 
                :key="page.id"
                @click="handleSelect(page.id)"
                class="result-item"
                :class="{ 'selected': index === selectedIndex }"
                @mouseenter="selectedIndex = index"
              >
                <div class="result-icon">
                  <span v-if="page.icon">{{ page.icon }}</span>
                  <FileText v-else :size="18" />
                </div>
                <div class="result-content">
                  <span class="result-title">{{ page.title || 'Untitled' }}</span>
                  <span class="result-meta">
                    <Clock :size="12" />
                    {{ formatDate(page.updatedAt) }}
                  </span>
                </div>
              </div>
            </template>
          </div>
          
          <!-- Footer -->
          <div class="search-footer">
            <div class="shortcut">
              <kbd>↑↓</kbd>
              <span>Navigate</span>
            </div>
            <div class="shortcut">
              <kbd>↵</kbd>
              <span>Open</span>
            </div>
            <div class="shortcut">
              <kbd>Esc</kbd>
              <span>Close</span>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 15vh;
  background: rgba(0, 0, 0, 0.3);
  backdrop-filter: blur(4px);
}

.search-modal {
  width: 100%;
  max-width: 640px;
  background: var(--bg-primary);
  border-radius: 12px;
  box-shadow: 
    0 0 0 1px rgba(0, 0, 0, 0.05),
    0 16px 70px rgba(0, 0, 0, 0.2);
  overflow: hidden;
}

.search-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-color);
}

.search-icon {
  color: var(--text-tertiary);
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  font-size: 16px;
  color: var(--text-primary);
}

.search-input::placeholder {
  color: var(--text-tertiary);
}

.close-btn {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-tertiary);
  border-radius: 6px;
  transition: all 0.15s ease;
}

.close-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}

.search-results {
  max-height: 400px;
  overflow-y: auto;
  padding: 8px;
}

.search-hint,
.no-results {
  padding: 48px 24px;
  text-align: center;
  color: var(--text-tertiary);
}

.hint-icon {
  margin-bottom: 12px;
  opacity: 0.5;
}

.search-hint p,
.no-results p {
  font-size: 14px;
}

.no-results span {
  font-size: 12px;
  display: block;
  margin-top: 4px;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.1s ease;
}

.result-item:hover,
.result-item.selected {
  background: var(--bg-tertiary);
}

.result-icon {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  color: var(--text-secondary);
  background: var(--bg-secondary);
  border-radius: 6px;
  flex-shrink: 0;
}

.result-content {
  flex: 1;
  min-width: 0;
}

.result-title {
  display: block;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.result-meta {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 2px;
}

.search-footer {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 10px 16px;
  background: var(--bg-secondary);
  border-top: 1px solid var(--border-color);
}

.shortcut {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--text-tertiary);
}

.shortcut kbd {
  padding: 2px 6px;
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: 4px;
  font-family: inherit;
  font-size: 11px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

/* Transitions */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.15s ease;
}

.modal-enter-active .search-modal,
.modal-leave-active .search-modal {
  transition: transform 0.15s ease, opacity 0.15s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-from .search-modal,
.modal-leave-to .search-modal {
  opacity: 0;
  transform: scale(0.95) translateY(-10px);
}
</style>
