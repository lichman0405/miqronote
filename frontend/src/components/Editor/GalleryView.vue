<script setup lang="ts">
import { computed } from 'vue'
import { usePageStore } from '../../stores/page'
import { FileText, Plus, Image } from 'lucide-vue-next'

const pageStore = usePageStore()

const entries = computed(() => pageStore.currentDatabaseEntries)

// Find cover image property if exists
const coverProperty = computed(() => {
  return pageStore.currentProperties.find(p => p.name.toLowerCase().includes('cover') || p.name.toLowerCase().includes('image'))
})

const getCover = (entry: any) => {
  if (coverProperty.value) {
    const pv = entry.propertyValues?.find((v: any) => v.propertyId === coverProperty.value?.id)
    if (pv?.value && pv.value.startsWith('http')) {
      return pv.value
    }
  }
  return null
}

const handleAddCard = async () => {
  if (pageStore.currentPage) {
    await pageStore.createNewPage('Untitled', pageStore.currentPage.id)
  }
}
</script>

<template>
  <div class="gallery-view">
    <div class="gallery-grid">
      <div 
        v-for="entry in entries" 
        :key="entry.id" 
        class="gallery-card"
        @click="pageStore.selectPage(entry.id)"
      >
        <div class="card-cover" :class="{ 'has-cover': getCover(entry) }">
          <img v-if="getCover(entry)" :src="getCover(entry)" alt="" />
          <div v-else class="cover-placeholder">
            <Image :size="32" />
          </div>
        </div>
        <div class="card-body">
          <div class="card-icon">
            <span v-if="entry.icon">{{ entry.icon }}</span>
            <FileText v-else :size="16" />
          </div>
          <h3 class="card-title">{{ entry.title || 'Untitled' }}</h3>
        </div>
      </div>

      <!-- Add Card -->
      <div class="gallery-card add-card" @click="handleAddCard">
        <div class="add-card-inner">
          <Plus :size="24" />
          <span>New</span>
        </div>
      </div>
    </div>

    <div v-if="!coverProperty" class="gallery-tip">
      <p>💡 Add a property named "Cover" or "Image" to display cover images on cards.</p>
    </div>
  </div>
</template>

<style scoped>
.gallery-view {
  flex: 1;
  overflow-y: auto;
  padding: 20px 0;
}

.gallery-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
}

.gallery-card {
  background: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.2s ease;
}

.gallery-card:hover {
  border-color: var(--accent-color);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.card-cover {
  height: 140px;
  background: var(--bg-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.card-cover.has-cover {
  background: transparent;
}

.card-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.cover-placeholder {
  color: var(--text-tertiary);
  opacity: 0.3;
}

.card-body {
  padding: 12px;
}

.card-icon {
  font-size: 24px;
  margin-bottom: 8px;
  color: var(--text-tertiary);
}

.card-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.add-card {
  border-style: dashed;
  min-height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.add-card:hover {
  background: var(--bg-secondary);
}

.add-card-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: var(--text-tertiary);
}

.gallery-tip {
  margin-top: 24px;
  padding: 12px 16px;
  background: var(--bg-secondary);
  border-radius: 8px;
  text-align: center;
}

.gallery-tip p {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 0;
}
</style>
