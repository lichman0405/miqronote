<script setup lang="ts">
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Placeholder from '@tiptap/extension-placeholder'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import Highlight from '@tiptap/extension-highlight'
import CharacterCount from '@tiptap/extension-character-count'
import Link from '@tiptap/extension-link'
import Image from '@tiptap/extension-image'
import TextAlign from '@tiptap/extension-text-align'
import CodeBlockLowlight from '@tiptap/extension-code-block-lowlight'
import { common, createLowlight } from 'lowlight'

import { watch, onBeforeUnmount, ref } from 'vue'
import { usePageStore } from '../../stores/page'
import Commands from './commands'
import suggestion from './suggestions'
import TableView from './TableView.vue'
import KanbanView from './KanbanView.vue'
import GalleryView from './GalleryView.vue'
import ShareModal from '../UI/ShareModal.vue'
import TemplateModal from '../UI/TemplateModal.vue'

import { debounce } from 'lodash-es'
import { Layout, FileText as FileTextIcon, Columns, Kanban, Grid3X3, LayoutGrid, Image as ImageIcon, Share2, BookTemplate, MoreHorizontal } from 'lucide-vue-next'
import 'tippy.js/dist/tippy.css'
import 'highlight.js/styles/github.css'

const lowlight = createLowlight(common)
const pageStore = usePageStore()
const emojiPickerOpen = ref(false)
const dbViewMode = ref<'table' | 'kanban' | 'gallery'>('table')
const showShareModal = ref(false)
const showTemplateModal = ref(false)
const templateMode = ref<'select' | 'save'>('select')

const commonEmojis = ['📝', '📄', '📁', '🏠', '🚀', '📚', '🎨', '💼', '📅', '💡', '🌟', '🛠️', '🎯', '📊', '💬', '🔥', '✨', '🎉', '📌', '🔖']

const saveContent = debounce(async () => {
  if (!pageStore.currentPage || !editor.value) return
  
  const json = editor.value.getJSON()
  const blocks = json.content?.map((node, index) => ({
    type: node.type,
    content: JSON.stringify(node),
    order: index,
  })) || []
  
  await pageStore.updateCurrentPageBlocks(blocks as any)
  console.log('Saved content')
}, 1000)

const editor = useEditor({
  content: '',
  extensions: [
    StarterKit.configure({
      codeBlock: false,
    }),
    Placeholder.configure({
      placeholder: 'Press "/" for commands, or just start typing...',
    }),
    TaskList,
    TaskItem.configure({
      nested: true,
    }),
    Commands.configure({
      suggestion,
    }),
    Highlight.configure({
      multicolor: true,
    }),
    Link.configure({
      openOnClick: false,
    }),
    Image,
    CodeBlockLowlight.configure({
      lowlight,
    }),
    TextAlign.configure({
      types: ['heading', 'paragraph', 'listItem', 'taskItem'],
    }),
    CharacterCount,
  ],
  editorProps: {
    attributes: {
      class: 'editor-content',
    },
  },
  onUpdate: () => {
    saveContent()
  },
})

watch(() => pageStore.currentPage?.id, (newId, oldId) => {
  if (!newId || !editor.value) return
  
  // Load content
  const blocks = pageStore.currentPage?.blocks || []
  if (blocks.length > 0) {
    const json = {
      type: 'doc',
      content: blocks.map((b: any) => JSON.parse(b.content))
    }
    editor.value.commands.setContent(json)
  } else {
    editor.value.commands.setContent('')
  }
})

onBeforeUnmount(() => {
  editor.value?.destroy()
})

const selectEmoji = (emoji: string) => {
  if (pageStore.currentPage) {
    pageStore.currentPage.icon = emoji
    pageStore.saveCurrentPage()
    emojiPickerOpen.value = false
  }
}

const removeIcon = () => {
  if (pageStore.currentPage) {
    pageStore.currentPage.icon = ''
    pageStore.saveCurrentPage()
    emojiPickerOpen.value = false
  }
}
</script>

<template>
  <div class="editor-wrapper">
    <div v-if="pageStore.currentPage" class="editor-container">
      <!-- Page Header -->
      <div class="page-header">
        <!-- Icon Picker -->
        <div class="icon-area">
          <button 
            class="icon-button"
            :class="{ 'has-icon': pageStore.currentPage.icon }"
            @click="emojiPickerOpen = !emojiPickerOpen"
          >
            <span v-if="pageStore.currentPage.icon" class="current-icon">{{ pageStore.currentPage.icon }}</span>
            <span v-else class="add-icon-text">Add icon</span>
          </button>
          
          <!-- Emoji Picker Dropdown -->
          <div v-if="emojiPickerOpen" class="emoji-picker">
            <div class="emoji-grid">
              <button 
                v-for="emoji in commonEmojis" 
                :key="emoji"
                class="emoji-item"
                @click="selectEmoji(emoji)"
              >
                {{ emoji }}
              </button>
            </div>
            <button v-if="pageStore.currentPage.icon" class="remove-icon-btn" @click="removeIcon">
              Remove icon
            </button>
          </div>
        </div>

        <!-- Title Input -->
        <input 
          v-model="pageStore.currentPage.title"
          @blur="pageStore.saveCurrentPage"
          class="page-title-input"
          placeholder="Untitled"
        />

        <!-- Page Actions -->
        <div class="page-actions">
          <button class="page-action-btn" @click="templateMode = 'save'; showTemplateModal = true" title="Save as Template">
            <BookTemplate :size="16" />
          </button>
          <button class="page-action-btn" @click="showShareModal = true" title="Export & Share">
            <Share2 :size="16" />
          </button>
        </div>

        <!-- View Controls -->
        <div class="view-controls">
          <button 
            class="view-btn" 
            :class="{ active: pageStore.currentPage.type === 'document' }"
            @click="pageStore.setPageType('document')"
          >
            <FileTextIcon :size="14" />
            <span>Document</span>
          </button>
          <button 
            class="view-btn" 
            :class="{ active: pageStore.currentPage.type === 'database' }"
            @click="pageStore.setPageType('database')"
          >
            <Layout :size="14" />
            <span>Database</span>
          </button>
        </div>
      </div>

      <!-- Editor Area -->
      <div class="editor-area">
        <template v-if="pageStore.currentPage.type === 'document'">
          <editor-content :editor="editor" />
        </template>
        <template v-else-if="pageStore.currentPage.type === 'database'">
          <!-- Database View Switcher -->
          <div class="db-view-switcher">
            <button 
              class="db-view-btn" 
              :class="{ active: dbViewMode === 'table' }"
              @click="dbViewMode = 'table'"
            >
              <Grid3X3 :size="14" />
              <span>Table</span>
            </button>
            <button 
              class="db-view-btn" 
              :class="{ active: dbViewMode === 'kanban' }"
              @click="dbViewMode = 'kanban'"
            >
              <LayoutGrid :size="14" />
              <span>Kanban</span>
            </button>
            <button 
              class="db-view-btn" 
              :class="{ active: dbViewMode === 'gallery' }"
              @click="dbViewMode = 'gallery'"
            >
              <ImageIcon :size="14" />
              <span>Gallery</span>
            </button>
          </div>

          <!-- Database Views -->
          <TableView v-if="dbViewMode === 'table'" />
          <KanbanView v-else-if="dbViewMode === 'kanban'" />
          <GalleryView v-else-if="dbViewMode === 'gallery'" />
        </template>
      </div>

      <!-- Footer Stats -->
      <div v-if="pageStore.currentPage.type === 'document'" class="editor-footer">
        <div class="stats">
          <span>{{ editor?.storage?.characterCount?.characters?.() || 0 }} characters</span>
          <span class="divider">•</span>
          <span>{{ editor?.storage?.characterCount?.words?.() || 0 }} words</span>
          <span class="divider">•</span>
          <span>~{{ Math.max(1, Math.ceil((editor?.storage?.characterCount?.words?.() || 0) / 200)) }} min read</span>
        </div>
      </div>
    </div>
    
    <!-- Empty State -->
    <div v-else class="empty-state">
      <div class="empty-icon">📝</div>
      <h3>No page selected</h3>
      <p>Select a page from the sidebar or create a new one to start writing</p>
    </div>
  </div>

  <!-- Modals -->
  <ShareModal :show="showShareModal" @close="showShareModal = false" />
  <TemplateModal :show="showTemplateModal" :mode="templateMode" @close="showTemplateModal = false" />
</template>

<style scoped>
.editor-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--bg-primary);
}

.editor-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  max-width: 900px;
  width: 100%;
  margin: 0 auto;
  padding: 0 96px;
  overflow-y: auto;
}

.page-header {
  padding-top: 80px;
  padding-bottom: 24px;
}

.icon-area {
  position: relative;
  margin-bottom: 12px;
}

.icon-button {
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 14px;
  color: var(--text-tertiary);
  transition: all 0.15s ease;
}

.icon-button:hover {
  background: var(--bg-tertiary);
}

.icon-button.has-icon {
  padding: 4px;
}

.current-icon {
  font-size: 72px;
  line-height: 1;
  display: block;
}

.add-icon-text {
  opacity: 0;
  transition: opacity 0.15s ease;
}

.page-header:hover .add-icon-text {
  opacity: 1;
}

.emoji-picker {
  position: absolute;
  top: 100%;
  left: 0;
  margin-top: 8px;
  padding: 12px;
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  box-shadow: var(--shadow-lg);
  z-index: 100;
  animation: scaleIn 0.15s ease-out;
}

.emoji-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 4px;
  margin-bottom: 8px;
}

.emoji-item {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  border-radius: 6px;
  transition: all 0.15s ease;
}

.emoji-item:hover {
  background: var(--bg-tertiary);
  transform: scale(1.1);
}

.remove-icon-btn {
  width: 100%;
  padding: 8px;
  font-size: 12px;
  color: var(--text-tertiary);
  border-radius: 4px;
  border-top: 1px solid var(--border-color);
  margin-top: 8px;
  padding-top: 12px;
}

.remove-icon-btn:hover {
  color: var(--danger-color);
  background: rgba(239, 68, 68, 0.05);
}

.page-title-input {
  width: 100%;
  font-size: 40px;
  font-weight: 700;
  line-height: 1.2;
  color: var(--text-primary);
}

.page-title-input::placeholder {
  color: var(--text-tertiary);
}

.page-actions {
  display: flex;
  gap: 8px;
  margin-top: 16px;
}

.page-action-btn {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--text-tertiary);
  transition: all 0.15s ease;
}

.page-action-btn:hover {
  background: var(--bg-secondary);
  color: var(--accent-color);
}

.view-controls {
  display: flex;
  gap: 8px;
  margin-top: 16px;
  padding-bottom: 8px;
}

.view-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-tertiary);
  transition: all 0.15s ease;
}

.view-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-secondary);
}

.view-btn.active {
  background: var(--bg-secondary);
  color: var(--text-primary);
  box-shadow: var(--shadow-sm);
}

.db-view-switcher {
  display: flex;
  gap: 4px;
  padding: 8px 0 16px;
  border-bottom: 1px solid var(--border-color);
  margin-bottom: 16px;
}

.db-view-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-tertiary);
  transition: all 0.15s ease;
}

.db-view-btn:hover {
  background: var(--bg-tertiary);
  color: var(--text-secondary);
}

.db-view-btn.active {
  background: var(--accent-color);
  color: white;
}

.editor-area {
  flex: 1;
  min-height: 400px;
}

.editor-footer {
  padding: 24px 0 48px;
  border-top: 1px solid var(--border-color);
  margin-top: 48px;
}

.stats {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--text-tertiary);
}

.divider {
  opacity: 0.5;
}

.empty-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  color: var(--text-tertiary);
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 16px;
  opacity: 0.5;
}

.empty-state h3 {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.empty-state p {
  font-size: 14px;
  max-width: 280px;
}
</style>

<style>
/* Global Editor Styles */
.editor-content {
  outline: none;
  font-size: 16px;
  line-height: 1.75;
  color: var(--text-primary);
  text-align: left;
}

.editor-content > * + * {
  margin-top: 0.75em;
}

.editor-content p.is-editor-empty:first-child::before {
  content: attr(data-placeholder);
  float: left;
  color: var(--text-tertiary);
  pointer-events: none;
  height: 0;
}

.editor-content h1 {
  font-size: 2em;
  font-weight: 700;
  margin-top: 1.5em;
  margin-bottom: 0.5em;
  line-height: 1.2;
}

.editor-content h2 {
  font-size: 1.5em;
  font-weight: 600;
  margin-top: 1.25em;
  margin-bottom: 0.5em;
  line-height: 1.3;
}

.editor-content h3 {
  font-size: 1.25em;
  font-weight: 600;
  margin-top: 1em;
  margin-bottom: 0.5em;
  line-height: 1.4;
}

.editor-content blockquote {
  padding-left: 16px;
  border-left: 3px solid var(--accent-color);
  color: var(--text-secondary);
  font-style: italic;
  margin: 1em 0;
}

.editor-content pre {
  background: var(--bg-secondary);
  border-radius: 8px;
  padding: 16px 20px;
  font-family: var(--font-mono);
  font-size: 14px;
  overflow-x: auto;
  margin: 1em 0;
  border: 1px solid var(--border-color);
}

.editor-content pre code {
  background: none;
  padding: 0;
  color: inherit;
  border: none;
}

.editor-content code {
  background: var(--accent-light);
  color: var(--accent-color);
  padding: 2px 6px;
  border-radius: 4px;
  font-family: var(--font-mono);
  font-size: 0.9em;
  border: 1px solid rgba(99, 102, 241, 0.1);
}

.editor-content ul,
.editor-content ol {
  padding-left: 24px;
}

.editor-content li {
  margin: 0.25em 0;
}

.editor-content ul[data-type="taskList"] {
  list-style: none;
  padding-left: 0;
}

.editor-content ul[data-type="taskList"] li {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.editor-content ul[data-type="taskList"] li > label {
  flex-shrink: 0;
  margin-top: 4px;
}

.editor-content ul[data-type="taskList"] li > div {
  flex: 1;
}

.editor-content ul[data-type="taskList"] input[type="checkbox"] {
  width: 18px;
  height: 18px;
  cursor: pointer;
  accent-color: var(--accent-color);
  border-radius: 4px;
}

.editor-content mark {
  background: rgba(255, 212, 0, 0.4);
  padding: 2px 0;
  border-radius: 2px;
}

.editor-content a {
  color: var(--accent-color);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.editor-content a:hover {
  color: var(--accent-hover);
}

.editor-content img {
  max-width: 100%;
  height: auto;
  border-radius: 8px;
  margin: 1em 0;
}

.editor-content hr {
  border: none;
  border-top: 1px solid var(--border-color);
  margin: 2em 0;
}

/* Code syntax highlighting */
.hljs-comment,
.hljs-quote {
  color: #6a737d;
}

.hljs-keyword,
.hljs-selector-tag {
  color: #d73a49;
}

.hljs-string,
.hljs-attr,
.hljs-addition {
  color: #032f62;
}

.hljs-number,
.hljs-literal {
  color: #005cc5;
}

.hljs-title,
.hljs-section {
  color: #6f42c1;
}

.hljs-name,
.hljs-selector-class {
  color: #22863a;
}

.hljs-deletion {
  color: #b31d28;
}
</style>
