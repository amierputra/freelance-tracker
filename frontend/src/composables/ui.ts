import { useColorMode, useLocalStorage, useMediaQuery } from '@vueuse/core'
import { ref, watch } from 'vue'

export const isDesktop = useMediaQuery('(min-width: 1024px)')
export const colorMode = useColorMode({ emitAuto: true, disableTransition: false })

export type ThemePalette = 'iris' | 'jade' | 'cobalt' | 'obsidian'

export const PALETTES: {
  id: ThemePalette
  name: string
  description: string
  swatches: [string, string, string]
}[] = [
  {
    id: 'iris',
    name: 'Royal Iris',
    description: 'Soft lavender alabaster, indigo-violet accent & velvet midnight wallet.',
    swatches: ['#F4F2F8', '#5B45D6', '#1A1433'],
  },
  {
    id: 'jade',
    name: 'Forest Jade',
    description: 'Fresh sage-stone canvas, botanical emerald accent & deep pine wallet.',
    swatches: ['#F3F5F2', '#156347', '#0F2A22'],
  },
  {
    id: 'cobalt',
    name: 'Midnight Cobalt',
    description: 'Crisp cool mist, electric royal blue accent & deep navy wallet.',
    swatches: ['#F1F4F9', '#2557D6', '#0E1A36'],
  },
  {
    id: 'obsidian',
    name: 'Obsidian & Teal',
    description: 'Neutral alabaster, sleek matte-black wallet & refined sea-teal accent.',
    swatches: ['#F4F5F5', '#0D7A72', '#141618'],
  },
]

export const themePalette = useLocalStorage<ThemePalette>('ft-palette', 'iris')

if (typeof document !== 'undefined') {
  watch(themePalette, (p) => {
    if (p === 'iris')
      document.documentElement.removeAttribute('data-palette')
    else
      document.documentElement.setAttribute('data-palette', p)
  }, { immediate: true })
}

export const paletteOpen = ref(false)
export const newClientOpen = ref(false)

export function toggleTheme() {
  colorMode.value = colorMode.state.value === 'dark' ? 'light' : 'dark'
}
