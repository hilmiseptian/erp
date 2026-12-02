import { computed, onMounted, reactive, ref, watch } from 'vue'
import branchService from '@/services/branchService'

const emptyForm = () => ({ name: '', city: '', address: '' })

export function useBranches() {
  const branches = ref([])
  const loading = ref(false)
  const saving = ref(false)
  const error = ref('')
  const notice = ref('')
  const searchInput = ref('')
  const search = ref('')
  const status = ref('all')
  const page = ref(1)
  const pagination = ref({ page: 1, limit: 20, total: 0, total_pages: 0 })
  const dialog = ref(false)
  const editing = ref(null)
  const formError = ref('')
  const form = reactive(emptyForm())
  const pageCount = computed(() => Math.max(pagination.value.total_pages, 1))

  async function load() {
    loading.value = true
    error.value = ''
    try {
      const { data } = await branchService.list({
        page: page.value,
        limit: 20,
        search: search.value,
        status: status.value === 'all' ? '' : status.value,
      })
      branches.value = data.data || []
      pagination.value = data.pagination || pagination.value
    } catch (err) {
      error.value = err.response?.data?.message || 'Failed to load branches.'
    } finally {
      loading.value = false
    }
  }

  watch([search, status], () => { page.value = 1; load() })
  watch(page, load)

  function openCreate() {
    editing.value = null
    Object.assign(form, emptyForm())
    formError.value = ''
    dialog.value = true
  }

  function openEdit(branch) {
    editing.value = branch
    Object.assign(form, {
      name: branch.name || '',
      city: branch.city || '',
      address: branch.address || '',
    })
    formError.value = ''
    dialog.value = true
  }

  async function save() {
    saving.value = true
    formError.value = ''
    const payload = {
      name: form.name.trim(),
      city: form.city.trim() || null,
      address: form.address.trim() || null,
    }
    try {
      if (editing.value) await branchService.update(editing.value.id, payload)
      else await branchService.create(payload)
      notice.value = editing.value ? 'Branch updated.' : 'Branch created.'
      dialog.value = false
      await load()
    } catch (err) {
      formError.value = err.response?.data?.message || 'Failed to save branch.'
    } finally {
      saving.value = false
    }
  }

  async function toggleActive(branch) {
    try {
      await branchService.setActive(branch.id, !branch.is_active)
      notice.value = branch.is_active ? 'Branch deactivated.' : 'Branch activated.'
      await load()
    } catch (err) {
      error.value = err.response?.data?.message || 'Failed to update branch status.'
    }
  }

  function applySearch() { search.value = searchInput.value.trim() }
  onMounted(load)

  return { branches, loading, saving, error, notice, searchInput, search, status, page, pagination, pageCount, dialog, editing, formError, form, load, openCreate, openEdit, save, toggleActive, applySearch }
}
