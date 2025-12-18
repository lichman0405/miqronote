<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { usePageStore } from '../../stores/page'
import { Plus, FileText, Trash2, GripVertical, Moon, Sun, Settings } from 'lucide-vue-next'
import draggable from 'vuedraggable'
import SettingsModal from '../UI/SettingsModal.vue'

const pageStore = usePageStore()
const isDark = ref(document.documentElement.classList.contains('dark'))
const showSettings = ref(false)

onMounted(() => {
  pageStore.fetchPages()
})

const handleCreatePage = async () => {
  const newPage = await pageStore.createNewPage()
  if (newPage) {
    pageStore.selectPage(newPage.id)
  }
}

const handleDeletePage = async (id: string, event: Event) => {
  event.stopPropagation()
  if (confirm('Are you sure you want to delete this page?')) {
    await pageStore.deletePage(id)
  }
}

const onDragEnd = () => {
  pageStore.updatePagesOrder(pageStore.pages)
}

const toggleDarkMode = () => {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
}
</script>

<template>
  <aside class="sidebar">
    <!-- Workspace Header -->
    <div class="workspace-header">
      <div class="workspace-info">
        <div class="workspace-icon">M</div>
        <span class="workspace-name">MiqroNote</span>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="quick-actions">
      <button class="action-btn" @click="handleCreatePage">
        <Plus :size="18" />
        <span>New Page</span>
      </button>
    </div>

    <!-- Pages Section -->
    <div class="section-header">
      <span class="section-title">Pages</span>
      <button class="icon-btn" @click="handleCreatePage">
        <Plus :size="14" />
      </button>
    </div>

    <nav class="pages-list">
      <div v-if="pageStore.loading && !pageStore.pages.length" class="loading-text">
        Loading...
      </div>
      
      <div v-else-if="!pageStore.pages.length" class="empty-text">
        No pages yet. Create one!
      </div>
      
      <draggable 
        v-else
        v-model="pageStore.pages" 
        item-key="id" 
        @end="onDragEnd"
        handle=".drag-handle"
        ghost-class="dragging"
        :animation="200"
      >
        <template #item="{ element: page }">
          <div 
            @click="pageStore.selectPage(page.id)"
            class="page-item"
            :class="{ 'active': pageStore.currentPage?.id === page.id }"
          >
            <div class="drag-handle">
              <GripVertical :size="12" />
            </div>
            
            <div class="page-icon">
              <span v-if="page.icon">{{ page.icon }}</span>
              <FileText v-else :size="16" />
            </div>
            
            <span class="page-title">{{ page.title || 'Untitled' }}</span>
            
            <button class="delete-btn" @click="handleDeletePage(page.id, $event)">
              <Trash2 :size="12" />
            </button>
          </div>
        </template>
      </draggable>
    </nav>

    <!-- Bottom Actions -->
    <div class="bottom-section">
      <button class="bottom-btn" @click="toggleDarkMode">
        <component :is="isDark ? Sun : Moon" :size="16" />
        <span>{{ isDark ? 'Light Mode' : 'Dark Mode' }}</span>
      </button>
      <button class="bottom-btn" @click="showSettings = true">
        <Settings :size="16" />
        <span>Settings</span>
      </button>
    </div>

    <!-- Modals -->
    <SettingsModal :show="showSettings" @close="showSettings = false" />
  </aside>
</template>

<style scoped>
.sidebar {
  width: 260px;
  height: 100%;
  background: var(--bg-secondary);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  user-select: none;
  /* Glassmorphism */
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
}
@supports (backdrop-filter: blur(20px)) {
  .sidebar {
    background: rgba(250, 250, 250, 0.85);
  }
  .dark .sidebar {
    background: rgba(30, 30, 30, 0.85);
  }
}

.dark .sidebar {
  background: var(--bg-secondary);
  border-right-color: var(--border-color);
}

.workspace-header {
  padding: 14px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.workspace-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.workspace-icon {
  width: 28px;
  height: 28px;
  background: linear-gradient(135deg, var(--accent-color), var(--accent-hover));
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: 700;
  font-size: 14px;
  box-shadow: 0 2px 8px rgba(99, 102, 241, 0.3);
}

.workspace-name {
  font-weight: 600;
  font-size: 14px;
  color: var(--text-primary);
}

.dark .workspace-name {
  color: var(--text-primary);
}

.quick-actions {
  padding: 8px 12px;
}

.action-btn {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  background: linear-gradient(135deg, var(--accent-color), var(--accent-hover));
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;
  box-shadow: 0 2px 8px rgba(79, 70, 229, 0.25);
}

.action-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(79, 70, 229, 0.35);
}

.action-btn:active {
  transform: translateY(0);
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 14px 8px;
}

.section-title {
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  color: var(--text-secondary);
}

.icon-btn {
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--text-secondary);
  border-radius: 4px;
  cursor: pointer;
  opacity: 0;
  transition: all 0.15s ease;
}

.section-header:hover .icon-btn {
  opacity: 1;
}

.icon-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}

.dark .icon-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}

.pages-list {
  flex: 1;
  overflow-y: auto;
  padding: 0 8px;
}

.loading-text,
.empty-text {
  padding: 12px 14px;
  font-size: 13px;
  color: var(--text-secondary);
}

.page-item {
  display: flex;
  align-items: center;
  padding: 6px 8px;
  margin-bottom: 2px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
  position: relative;
  color: var(--text-primary);
}

.page-item:hover {
  background: var(--bg-tertiary);
}

.page-item.active {
  background: var(--bg-tertiary); /* Consider a distinctive active usage? Or just tertiary */
  color: var(--accent-color);
  font-weight: 500;
}

.dark .page-item:hover {
  background: var(--bg-tertiary);
}

.dark .page-item.active {
  background: var(--bg-tertiary);
}

.page-item.dragging {
  opacity: 0.5;
  background: var(--accent-light);
}

.drag-handle {
  width: 18px;
  height: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-tertiary);
  cursor: grab;
  opacity: 0;
  transition: opacity 0.15s ease;
  margin-right: 2px;
}

.page-item:hover .drag-handle {
  opacity: 1;
}

.drag-handle:hover {
  color: var(--text-secondary);
}

.page-icon {
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 8px;
  font-size: 16px;
  color: var(--text-secondary);
}

.page-title {
  flex: 1;
  font-size: 14px;
  color: inherit; /* Inherit from page-item */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.dark .page-title {
  color: inherit;
}

.delete-btn {
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--text-tertiary);
  border-radius: 4px;
  cursor: pointer;
  opacity: 0;
  transition: all 0.15s ease;
}

.page-item:hover .delete-btn {
  opacity: 1;
}

.delete-btn:hover {
  background: rgba(239, 68, 68, 0.1); /* Red-500 optimized opacity */
  color: var(--danger-color);
}

.bottom-section {
  padding: 8px;
  border-top: 1px solid var(--border-color);
  margin-top: auto;
}

.dark .bottom-section {
  border-top-color: var(--border-color);
}

.bottom-btn {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  background: transparent;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.15s ease;
}

.bottom-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}

.dark .bottom-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}
</style>
