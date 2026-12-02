import api from './api'

const categoryService = {
  branches() { return api.get('/categories/branches') },
  categories(params = {}) { return api.get('/categories', { params }) },
  createCategory(payload) { return api.post('/categories', payload) },
  updateCategory(id, payload) { return api.put(`/categories/${id}`, payload) },
  setCategoryActive(id, is_active) { return api.patch(`/categories/${id}/status`, { is_active }) },
  subcategories(params = {}) { return api.get('/subcategories', { params }) },
  createSubcategory(payload) { return api.post('/subcategories', payload) },
  updateSubcategory(id, payload) { return api.put(`/subcategories/${id}`, payload) },
  setSubcategoryActive(id, is_active) { return api.patch(`/subcategories/${id}/status`, { is_active }) },
}

export default categoryService
