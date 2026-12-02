import './app.css'
import 'vue-sonner/style.css'

import { createInertiaApp } from '@inertiajs/vue3'
import { type DefineComponent, createApp, h } from 'vue'
import { i18n } from '@/i18n'

const pages = import.meta.glob<DefineComponent>('./pages/**/*.vue', { eager: true })

createInertiaApp({
  title: (title) => (title ? `${title} - Go SingleAdmin` : 'Go SingleAdmin'),
  resolve: (name) => {
    const page = pages[`./pages/${name}.vue`]
    if (!page) {
      throw new Error(`Inertia page not found: ./pages/${name}.vue`)
    }
    return page
  },
  setup({ el, App, props, plugin }) {
    createApp({ render: () => h(App, props) })
      .use(plugin)
      .use(i18n)
      .mount(el)
  },
  progress: {
    color: '#18181b',
  },
})
