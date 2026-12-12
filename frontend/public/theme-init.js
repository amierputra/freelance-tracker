// Apply the saved color mode and palette before first paint (same key/values as useColorMode).
try {
  const m = localStorage.getItem('vueuse-color-scheme') || 'auto'
  if (m === 'dark' || (m === 'auto' && matchMedia('(prefers-color-scheme: dark)').matches))
    document.documentElement.classList.add('dark')
  const p = localStorage.getItem('ft-palette') || 'iris'
  if (p !== 'iris')
    document.documentElement.setAttribute('data-palette', p)
}
catch {}
