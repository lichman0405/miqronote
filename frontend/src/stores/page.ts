import { defineStore } from 'pinia'
import {
    GetPages, CreatePage, GetPage, SavePage, UpdateBlocks, DeletePage,
    SearchPages, UpdatePageOrder, UpdatePageType, GetDatabaseEntries,
    GetProperties, UpdateProperty, DeleteProperty, UpdatePropertyValue, GetPropertyValues
} from '../../wailsjs/go/main/App'
import type { models } from '../../wailsjs/go/models'

export const usePageStore = defineStore('page', {
    state: () => ({
        pages: [] as models.Page[],
        searchResults: [] as models.Page[],
        currentPage: null as models.Page | null,
        currentDatabaseEntries: [] as models.Page[],
        currentProperties: [] as models.Property[],
        loading: false,
        error: null as string | null,
    }),

    actions: {
        async fetchPages() {
            this.loading = true
            try {
                this.pages = await GetPages()
            } catch (e: any) {
                this.error = e.message
            } finally {
                this.loading = false
            }
        },

        async createNewPage(title: string = 'Untitled', parentId: string | null = null) {
            try {
                const newPage = await CreatePage(title, parentId)
                await this.fetchPages()
                if (parentId) {
                    await this.fetchDatabaseEntries(parentId)
                }
                return newPage
            } catch (e: any) {
                this.error = e.message
                return null
            }
        },

        async selectPage(id: string) {
            this.loading = true
            try {
                this.currentPage = await GetPage(id)
                if (this.currentPage?.type === 'database') {
                    await Promise.all([
                        this.fetchDatabaseEntries(id),
                        this.fetchProperties(id)
                    ])
                }
            } catch (e: any) {
                this.error = e.message
            } finally {
                this.loading = false
            }
        },

        async saveCurrentPage() {
            if (!this.currentPage) return
            try {
                await SavePage(this.currentPage)
                await this.fetchPages()
            } catch (e: any) {
                this.error = e.message
            }
        },

        async updateCurrentPageBlocks(blocks: models.Block[]) {
            if (!this.currentPage) return
            try {
                await UpdateBlocks(this.currentPage.id, blocks)
                this.currentPage.blocks = blocks
            } catch (e: any) {
                this.error = e.message
            }
        },

        async setPageType(type: 'document' | 'database') {
            if (!this.currentPage) return
            try {
                await UpdatePageType(this.currentPage.id, type)
                this.currentPage.type = type
                if (type === 'database') {
                    // Load both entries and properties when switching to database mode
                    await Promise.all([
                        this.fetchDatabaseEntries(this.currentPage.id),
                        this.fetchProperties(this.currentPage.id)
                    ])
                }
            } catch (e: any) {
                this.error = e.message
            }
        },

        async fetchDatabaseEntries(dbId: string) {
            try {
                const entries = await GetDatabaseEntries(dbId)
                // For each entry, we also need its property values
                const entriesWithValues = await Promise.all(entries.map(async (entry) => {
                    const values = await GetPropertyValues(entry.id)
                    return { ...entry, propertyValues: values }
                }))
                this.currentDatabaseEntries = entriesWithValues as any
            } catch (e: any) {
                this.error = e.message
            }
        },

        async fetchProperties(dbId: string) {
            try {
                this.currentProperties = await GetProperties(dbId)
            } catch (e: any) {
                this.error = e.message
            }
        },

        async addProperty(name: string, type: string) {
            if (!this.currentPage) return
            try {
                console.log('Store addProperty called:', { pageId: this.currentPage.id, name, type })
                const prop = {
                    id: '',
                    pageId: this.currentPage.id,
                    name,
                    type,
                    options: '',
                }
                console.log('Calling UpdateProperty with:', prop)
                const newProp = await UpdateProperty(prop as any)
                console.log('UpdateProperty returned:', newProp)
                this.currentProperties.push(newProp)
            } catch (e: any) {
                console.error('addProperty error:', e)
                this.error = e.message
            }
        },

        async removeProperty(id: string) {
            try {
                await DeleteProperty(id)
                this.currentProperties = this.currentProperties.filter(p => p.id !== id)
            } catch (e: any) {
                this.error = e.message
            }
        },

        async updatePropValue(entryPageId: string, propId: string, value: string) {
            try {
                await UpdatePropertyValue(entryPageId, propId, value)
                // Locally update the state
                const entry = this.currentDatabaseEntries.find(e => e.id === entryPageId)
                if (entry) {
                    const values = (entry as any).propertyValues || []
                    const existingIdx = values.findIndex((v: any) => v.propertyId === propId)
                    if (existingIdx > -1) {
                        values[existingIdx].value = value
                    } else {
                        values.push({ pageId: entryPageId, propertyId: propId, value })
                    }
                    (entry as any).propertyValues = values
                }
            } catch (e: any) {
                this.error = e.message
            }
        },

        async deletePage(id: string) {
            try {
                const parentId = this.pages.find(p => p.id === id)?.parentId || this.currentPage?.parentId
                await DeletePage(id)
                if (this.currentPage?.id === id) {
                    this.currentPage = null
                }
                await this.fetchPages()
                if (parentId) {
                    await this.fetchDatabaseEntries(parentId)
                }
            } catch (e: any) {
                this.error = e.message
            }
        },

        async searchPages(query: string) {
            if (!query) {
                this.searchResults = []
                return
            }
            try {
                this.searchResults = await SearchPages(query)
            } catch (e: any) {
                this.error = e.message
            }
        },

        async updatePagesOrder(pages: models.Page[]) {
            this.pages = pages
            try {
                const ids = pages.map(p => p.id)
                await UpdatePageOrder(ids)
            } catch (e: any) {
                this.error = e.message
            }
        }
    },
})
