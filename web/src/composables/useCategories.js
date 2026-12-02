import { computed, onMounted, reactive, ref, watch } from 'vue'
import categoryService from '@/services/categoryService'

const blankForm = () => ({ name: '', sort_order: 0, branch_ids: [], category_id: '', is_active: true })

export function useCategories() {
  const categories = ref([])
  const subcategories = ref([])
  const branches = ref([])
  const loading = ref(false)
  const saving = ref(false)
  const error = ref('')
  const notice = ref('')
  const status = ref('all')
  const activeTab = ref('categories')
  const editor = ref('')
  const editing = ref(null)
  const formError = ref('')
  const form = reactive(blankForm())
  const activeCategories = computed(() => categories.value.filter((category) => category.is_active))
  const visibleCategories = computed(() => categories.value.filter((category) => status.value === 'all' || category.is_active === (status.value === 'active')))
  const visibleSubcategories = computed(() => subcategories.value.filter((subcategory) => status.value === 'all' || subcategory.is_active === (status.value === 'active')))

  async function load() {
    loading.value = true
    error.value = ''
    try {
      const [categoryResponse, subcategoryResponse, branchResponse] = await Promise.all([
        categoryService.categories(),
        categoryService.subcategories(),
        categoryService.branches(),
      ])
      categories.value = categoryResponse.data.data || []
      subcategories.value = subcategoryResponse.data.data || []
      branches.value = branchResponse.data.data || []
    } catch (err) {
      error.value = err.response?.data?.message || 'Failed to load categories and subcategories.'
    } finally {
      loading.value = false
    }
  }

  function openCreate(type) {
    editor.value = type
    editing.value = null
    Object.assign(form, blankForm(), {
      category_id: activeCategories.value[0]?.id ? String(activeCategories.value[0].id) : '',
    })
    formError.value = ''
  }

  function openEdit(type, record) {
    editor.value = type
    editing.value = record
    formError.value = ''
    Object.assign(form, blankForm(), {
      name: record.name,
      sort_order: record.sort_order || 0,
      branch_ids: type === 'category' ? record.branches.map((branch) => branch.id) : [],
      category_id: record.category_id ? String(record.category_id) : '',
      is_active: record.is_active,
    })
  }

  async function save() {
    saving.value = true
    formError.value = ''
    const payload = { name: form.name.trim() }
    try {
      if (editor.value === 'category') {
        payload.sort_order = Number(form.sort_order)
        payload.branch_ids = form.branch_ids.map(Number)
        payload.is_active = form.is_active
        if (editing.value) await categoryService.updateCategory(editing.value.id, payload)
        else await categoryService.createCategory(payload)
      } else {
        payload.category_id = Number(form.category_id)
        payload.is_active = form.is_active
        if (editing.value) await categoryService.updateSubcategory(editing.value.id, payload)
        else await categoryService.createSubcategory(payload)
      }
      notice.value = `${editor.value === 'category' ? 'Category' : 'Subcategory'} ${editing.value ? 'updated' : 'created'}.`
      editor.value = ''
      await load()
    } catch (err) {
      formError.value = err.response?.data?.message || 'Failed to save the record.'
    } finally {
      saving.value = false
    }
  }

  async function toggleActive(type, record) {
    try {
      if (type === 'category') await categoryService.setCategoryActive(record.id, !record.is_active)
      else await categoryService.setSubcategoryActive(record.id, !record.is_active)
      notice.value = `${type === 'category' ? 'Category' : 'Subcategory'} ${record.is_active ? 'deactivated' : 'activated'}.`
      await load()
    } catch (err) {
      error.value = err.response?.data?.message || 'Failed to update status.'
    }
  }

  onMounted(load)
  return { categories, visibleCategories, activeCategories, subcategories, visibleSubcategories, branches, loading, saving, error, notice, status, activeTab, editor, editing, formError, form, load, openCreate, openEdit, save, toggleActive }
}
