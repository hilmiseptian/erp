import api from './api'

const branchService = {
  list(params = {}) { return api.get('/branches', { params }) },
  create(payload) { return api.post('/branches', payload) },
  update(id, payload) { return api.put(`/branches/${id}`, payload) },
  setActive(id, is_active) { return api.patch(`/branches/${id}/status`, { is_active }) },
}

export default branchService
