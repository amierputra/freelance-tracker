// Apply the saved color mode and palette before first paint (same key/values as useColorMode).
try {
  var m = localStorage.getItem('vueuse-color-scheme') || 'auto'
  if (m === 'dark' || (m === 'auto' && matchMedia('(prefers-color-scheme: dark)').matches))
    document.documentElement.classList.add('dark')
  var p = localStorage.getItem('ft-palette') || 'iris'
  if (p && p !== 'iris')
    document.documentElement.setAttribute('data-palette', p)
} catch (e) {}
