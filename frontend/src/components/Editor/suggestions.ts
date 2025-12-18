import { VueRenderer } from '@tiptap/vue-3'
import tippy from 'tippy.js'
import SlashMenu from './SlashMenu.vue'
import {
    Heading1,
    Heading2,
    Heading3,
    Text,
    List,
    ListOrdered,
    CheckSquare,
    Quote,
    Code,
    ImageIcon,
    Highlighter,
    Eraser,
    AlignLeft,
    AlignCenter,
    AlignRight,
    AlignJustify,
} from 'lucide-vue-next'

export default {
    items: ({ query }: { query: string }) => {
        return [
            {
                title: 'Text',
                description: 'Just start writing with plain text.',
                icon: Text,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setParagraph().run()
                },
            },
            {
                title: 'Heading 1',
                description: 'Big section heading.',
                icon: Heading1,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setNode('heading', { level: 1 }).run()
                },
            },
            {
                title: 'Heading 2',
                description: 'Medium section heading.',
                icon: Heading2,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setNode('heading', { level: 2 }).run()
                },
            },
            {
                title: 'Heading 3',
                description: 'Small section heading.',
                icon: Heading3,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setNode('heading', { level: 3 }).run()
                },
            },
            {
                title: 'Bullet List',
                description: 'Create a simple bulleted list.',
                icon: List,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).toggleBulletList().run()
                },
            },
            {
                title: 'Numbered List',
                description: 'Create a list with numbering.',
                icon: ListOrdered,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).toggleOrderedList().run()
                },
            },
            {
                title: 'To-do List',
                description: 'Track tasks with a to-do list.',
                icon: CheckSquare,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).toggleTaskList().run()
                },
            },
            {
                title: 'Quote',
                description: 'Capture a quotation.',
                icon: Quote,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).toggleBlockquote().run()
                },
            },
            {
                title: 'Code Block',
                description: 'Capture a code snippet.',
                icon: Code,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).toggleCodeBlock().run()
                },
            },
            {
                title: 'Highlight',
                description: 'Highlight important text.',
                icon: Highlighter,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).toggleHighlight().run()
                },
            },
            {
                title: 'Clear Formatting',
                description: 'Remove all text styles.',
                icon: Eraser,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).unsetAllMarks().clearNodes().run()
                },
            },
            {
                title: 'Image',
                description: 'Upload or embed an image.',
                icon: Image,
                command: ({ editor, range }: any) => {
                    const input = document.createElement('input')
                    input.type = 'file'
                    input.accept = 'image/*'
                    input.onchange = () => {
                        const file = input.files?.[0]
                        if (!file) return
                        const reader = new FileReader()
                        reader.onload = () => {
                            editor.chain().focus().deleteRange(range).setImage({ src: reader.result as string }).run()
                        }
                        reader.readAsDataURL(file)
                    }
                    input.click()
                },
            },
            {
                title: 'Align Left (左对齐)',
                description: 'Align text to the left.',
                icon: AlignLeft,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setTextAlign('left').run()
                },
            },
            {
                title: 'Align Center (居中对齐)',
                description: 'Center align text.',
                icon: AlignCenter,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setTextAlign('center').run()
                },
            },
            {
                title: 'Align Right (右对齐)',
                description: 'Align text to the right.',
                icon: AlignRight,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setTextAlign('right').run()
                },
            },
            {
                title: 'Align Justify (两端对齐)',
                description: 'Justify text alignment.',
                icon: AlignJustify,
                command: ({ editor, range }: any) => {
                    editor.chain().focus().deleteRange(range).setTextAlign('justify').run()
                },
            },
        ].filter(item => {
            const search = query.toLowerCase()
            return item.title.toLowerCase().includes(search) ||
                item.description.toLowerCase().includes(search)
        }).slice(0, 10)

    },

    render: () => {
        let component: VueRenderer
        let popup: any

        return {
            onStart: (props: any) => {
                component = new VueRenderer(SlashMenu, {
                    props,
                    editor: props.editor,
                })

                if (!props.clientRect) {
                    return
                }

                popup = (tippy as any)(document.body, {
                    getReferenceClientRect: props.clientRect,
                    appendTo: () => document.body,
                    content: component.element,
                    showOnCreate: true,
                    interactive: true,
                    trigger: 'manual',
                    placement: 'bottom-start',
                })
            },

            onUpdate(props: any) {
                component.updateProps(props)

                if (!props.clientRect) {
                    return
                }

                popup[0].setProps({
                    getReferenceClientRect: props.clientRect,
                })
            },

            onKeyDown(props: any) {
                if (props.event.key === 'Escape') {
                    popup[0].hide()
                    return true
                }

                return (component.ref as any)?.onKeyDown(props.event)
            },

            onExit() {
                popup[0].destroy()
                component.destroy()
            },
        }
    },
}
