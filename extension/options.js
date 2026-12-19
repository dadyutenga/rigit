async function load() {
  const stored = await chrome.storage.sync.get(['baseUrl', 'token'])
  document.getElementById('baseUrl').value = stored.baseUrl || 'http://localhost:8088'
  document.getElementById('token').value = stored.token || ''
}

document.getElementById('save').addEventListener('click', async () => {
  await chrome.storage.sync.set({
    baseUrl: document.getElementById('baseUrl').value.trim(),
    token: document.getElementById('token').value.trim(),
  })
  document.getElementById('status').textContent = 'Saved.'
})

void load()
