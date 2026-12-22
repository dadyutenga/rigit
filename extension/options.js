async function load() {
  const stored = await chrome.storage.sync.get(['baseUrl', 'token'])
  document.getElementById('baseUrl').value = stored.baseUrl || 'http://localhost:8088'
  document.getElementById('token').value = stored.token || ''
}

document.getElementById('save').addEventListener('click', async () => {
  const baseUrl = document.getElementById('baseUrl').value.trim()
  const origin = new URL(baseUrl).origin + '/*'
  const granted = await chrome.permissions.request({ origins: [origin] })
  if (!granted) {
    document.getElementById('status').textContent = 'Permission to reach that RigIT URL was not granted.'
    return
  }
  await chrome.storage.sync.set({
    baseUrl,
    token: document.getElementById('token').value.trim(),
  })
  document.getElementById('status').textContent = 'Saved.'
})

void load()
