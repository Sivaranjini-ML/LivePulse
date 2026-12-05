const API_BASE_URL = (import.meta.env.VITE_API_URL || 'https://livepulse-1.onrender.com/api').replace(/\/+$/, '')

const TOKEN_STORAGE_KEY = 'livepulse_token'
const USER_STORAGE_KEY = 'livepulse_user'
const VOTER_STORAGE_KEY = 'livepulse_voter_id'

export function getStoredToken() {
  return localStorage.getItem(TOKEN_STORAGE_KEY) || ''
}

export function getStoredUser() {
  try {
    const raw = localStorage.getItem(USER_STORAGE_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

export function saveAuthSession(token, user) {
  localStorage.setItem(TOKEN_STORAGE_KEY, token)
  localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(user))
}

export function clearAuthSession() {
  localStorage.removeItem(TOKEN_STORAGE_KEY)
  localStorage.removeItem(USER_STORAGE_KEY)
}

export function getOrCreateVoterId() {
  let voterId = localStorage.getItem(VOTER_STORAGE_KEY)
  if (!voterId) {
    voterId =
      typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID()
        : `voter-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
    localStorage.setItem(VOTER_STORAGE_KEY, voterId)
  }
  return voterId
}

async function apiRequest(path, options = {}) {
  const token = getStoredToken()
  const voterId = getOrCreateVoterId()

  const headers = {
    'X-Voter-ID': voterId,
    ...(options.body ? { 'Content-Type': 'application/json' } : {}),
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...(options.headers || {}),
  }

  let response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      ...options,
      headers,
    })
  } catch {
    throw new Error(`Unable to reach LivePulse API at ${API_BASE_URL}`)
  }

  let data = null
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    data = await response.json()
  }

  if (!response.ok) {
    const error = new Error(data?.error || `Request failed with status ${response.status}`)
    error.status = response.status
    throw error
  }

  return data
}

export function getHealth() {
  return apiRequest('/health')
}

export function registerUser(payload) {
  return apiRequest('/auth/register', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function loginUser(payload) {
  return apiRequest('/auth/login', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function getCurrentUser() {
  return apiRequest('/auth/me')
}

export function listPolls(page = 1, limit = 24) {
  return apiRequest(`/polls?page=${page}&limit=${limit}`)
}

export function listMyPolls(page = 1, limit = 24) {
  return apiRequest(`/polls/mine?page=${page}&limit=${limit}`)
}

export function createPoll(payload) {
  return apiRequest('/polls', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function getPollDetails(pollId) {
  return apiRequest(`/polls/${pollId}`)
}

export function castVote(pollId, optionIds) {
  return apiRequest(`/polls/${pollId}/vote`, {
    method: 'POST',
    body: JSON.stringify({
      option_ids: optionIds,
      voter_id: getOrCreateVoterId(),
    }),
  })
}

export function closePoll(pollId) {
  return apiRequest(`/polls/${pollId}/close`, {
    method: 'PATCH',
  })
}

export function deletePoll(pollId) {
  return apiRequest(`/polls/${pollId}`, {
    method: 'DELETE',
  })
}

export function buildPollWebSocketUrl(pollId) {
  const wsBase = API_BASE_URL.replace(/^http:/i, 'ws:').replace(/^https:/i, 'wss:')
  return `${wsBase}/ws/polls/${pollId}`
}

export { API_BASE_URL }
