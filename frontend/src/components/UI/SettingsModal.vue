<script setup lang="ts">
import { ref } from 'vue'
import { X, Monitor, Moon, Sun, Database, Info, ExternalLink, Trash2 } from 'lucide-vue-next'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits(['close'])

const activeTab = ref('general')

const currentTheme = ref(document.documentElement.classList.contains('dark') ? 'dark' : 'light')

const toggleTheme = (theme: 'light' | 'dark') => {
  currentTheme.value = theme
  document.documentElement.classList.toggle('dark', theme === 'dark')
}

const handleClearData = () => {
  if (confirm('Are you SURE you want to clear all data? This cannot be undone.')) {
    // This would need a backend API, but let's just mock for now or implement if easy
    alert('This feature will be available in a future update for safety.')
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="show" class="modal-overlay" @click.self="emit('close')">
        <div class="settings-modal animate-scale-in">
          <aside class="settings-sidebar">
            <div class="sidebar-header">Settings</div>
            <nav class="settings-nav">
              <button 
                class="nav-item" 
                :class="{ active: activeTab === 'general' }"
                @click="activeTab = 'general'"
              >
                <Monitor :size="16" />
                <span>Appearance</span>
              </button>
              <button 
                class="nav-item" 
                :class="{ active: activeTab === 'data' }"
                @click="activeTab = 'data'"
              >
                <Database :size="16" />
                <span>Data Management</span>
              </button>
              <button 
                class="nav-item" 
                :class="{ active: activeTab === 'about' }"
                @click="activeTab = 'about'"
              >
                <Info :size="16" />
                <span>About</span>
              </button>
            </nav>
          </aside>

          <main class="settings-content">
            <header class="content-header">
              <button class="close-btn" @click="emit('close')">
                <X :size="20" />
              </button>
            </header>

            <!-- Appearance Tab -->
            <section v-if="activeTab === 'general'" class="tab-pane">
              <h3>Appearance</h3>
              <p class="subtitle">Customize how MiqroNote looks on your device.</p>
              
              <div class="setting-group">
                <label>Theme</label>
                <div class="theme-selector">
                  <button 
                    class="theme-btn" 
                    :class="{ active: currentTheme === 'light' }"
                    @click="toggleTheme('light')"
                  >
                    <Sun :size="20" />
                    <span>Light</span>
                  </button>
                  <button 
                    class="theme-btn" 
                    :class="{ active: currentTheme === 'dark' }"
                    @click="toggleTheme('dark')"
                  >
                    <Moon :size="20" />
                    <span>Dark</span>
                  </button>
                </div>
              </div>
            </section>

            <!-- Data Tab -->
            <section v-if="activeTab === 'data'" class="tab-pane">
              <h3>Data Management</h3>
              <p class="subtitle">Manage your local storage and exports.</p>
              
              <div class="setting-item danger">
                <div class="item-info">
                  <div class="item-label">Clear All Data</div>
                  <div class="item-desc">Permanently delete all pages and databases.</div>
                </div>
                <button class="danger-btn" @click="handleClearData">
                  <Trash2 :size="16" />
                  <span>Clear All</span>
                </button>
              </div>
            </section>

            <!-- About Tab -->
            <section v-if="activeTab === 'about'" class="tab-pane">
              <h3>About MiqroNote</h3>
              <div class="about-card">
                <div class="app-logo">M</div>
                <div class="app-info">
                  <div class="app-name">MiqroNote v1.0.0</div>
                  <div class="app-desc">A lightweight, local-first Notion clone built with Wails and Vue.</div>
                </div>
              </div>
              
              <div class="link-list">
                <a href="https://github.com" target="_blank" class="link-item">
                  <span>GitHub Repository</span>
                  <ExternalLink :size="14" />
                </a>
              </div>
            </section>
          </main>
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
  background: rgba(0, 0, 0, 0.4);
  backdrop-filter: blur(8px);
  display: flex;
  align-items: center;
  justify-content: center;
}

.settings-modal {
  width: 800px;
  height: 600px;
  background: var(--bg-primary);
  border-radius: 12px;
  display: flex;
  box-shadow: var(--shadow-lg);
  overflow: hidden;
  border: 1px solid var(--border-color);
}

.settings-sidebar {
  width: 240px;
  background: var(--bg-secondary);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: 24px 20px 12px;
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
  color: var(--text-tertiary);
  letter-spacing: 0.05em;
}

.settings-nav {
  padding: 8px;
}

.nav-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 14px;
  color: var(--text-secondary);
  transition: all 0.2s ease;
}

.nav-item:hover {
  background: var(--bg-tertiary);
  color: var(--text-primary);
}

.nav-item.active {
  background: var(--bg-tertiary);
  color: var(--text-primary);
  font-weight: 500;
}

.settings-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: var(--bg-primary);
  position: relative;
}

.content-header {
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 16px;
}

.close-btn {
  color: var(--text-tertiary);
  transition: color 0.2s;
}

.close-btn:hover {
  color: var(--text-primary);
}

.tab-pane {
  padding: 0 40px 40px;
  overflow-y: auto;
}

h3 {
  font-size: 24px;
  font-weight: 700;
  margin-bottom: 8px;
  color: var(--text-primary);
}

.subtitle {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 32px;
}

.setting-group {
  margin-bottom: 24px;
}

.setting-group label {
  display: block;
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 12px;
  color: var(--text-secondary);
}

.theme-selector {
  display: flex;
  gap: 12px;
}

.theme-btn {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: var(--bg-secondary);
  color: var(--text-primary);
  transition: all 0.2s;
}

.theme-btn:hover {
  border-color: var(--accent-color);
  background: var(--bg-tertiary);
}

.theme-btn.active {
  border-color: var(--accent-color);
  background: var(--accent-light);
  color: var(--accent-color);
  box-shadow: 0 0 0 1px var(--accent-color);
}

.setting-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 0;
  border-bottom: 1px solid var(--border-color);
}

.setting-item.danger .item-label {
  color: var(--danger-color);
}

.item-info {
  flex: 1;
}

.item-label {
  font-weight: 500;
  margin-bottom: 4px;
}

.item-desc {
  font-size: 12px;
  color: var(--text-tertiary);
}

.danger-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  border-radius: 6px;
  background: rgba(239, 68, 68, 0.1);
  color: var(--danger-color);
  font-weight: 500;
  transition: background 0.2s;
}

.danger-btn:hover {
  background: rgba(239, 68, 68, 0.2);
}

.about-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
  background: var(--bg-secondary);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  margin-bottom: 24px;
}

.app-logo {
  width: 48px;
  height: 48px;
  background: var(--accent-color);
  color: white;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  font-size: 24px;
}

.app-name {
  font-weight: 600;
  font-size: 16px;
}

.app-desc {
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 4px;
}

.link-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.link-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: var(--bg-secondary);
  border-radius: 8px;
  color: var(--text-primary);
  text-decoration: none;
  font-size: 14px;
  border: 1px solid var(--border-color);
  transition: all 0.2s;
}

.link-item:hover {
  border-color: var(--accent-color);
  background: var(--bg-tertiary);
}

/* Modal Transition */
.modal-enter-active, .modal-leave-active {
  transition: opacity 0.3s ease;
}

.modal-enter-from, .modal-leave-to {
  opacity: 0;
}
</style>
