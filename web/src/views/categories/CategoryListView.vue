<script setup>
import { Archive, FolderTree, Plus, RefreshCw, Tags, Pencil, X } from 'lucide-vue-next'
import { useCategories } from '@/composables/useCategories'

const { visibleCategories, activeCategories, visibleSubcategories, subcategories, branches, loading, saving, error, notice, status, activeTab, editor, editing, formError, form, load, openCreate, openEdit, save, toggleActive } = useCategories()
</script>

<template>
  <section class="space-y-6">
    <header class="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
      <div class="flex items-center gap-3"><Tags :size="25" class="text-blue-600" aria-hidden="true" /><div><h1 class="text-2xl font-bold text-slate-800">Categories</h1><p class="text-sm text-slate-500">Manage item categories and their subcategories.</p></div></div>
      <button class="inline-flex items-center justify-center gap-2 rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-blue-700" @click="openCreate(activeTab === 'categories' ? 'category' : 'subcategory')"><Plus :size="18" />Add {{ activeTab === 'categories' ? 'Category' : 'Subcategory' }}</button>
    </header>
    <div v-if="notice" role="status" class="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{{ notice }}</div>
    <div v-if="error" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }} <button class="ml-2 underline" @click="load">Retry</button></div>

    <div class="flex flex-col gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row sm:items-center sm:justify-between">
      <div class="flex gap-2" role="group" aria-label="Master category views">
        <button type="button" :aria-pressed="activeTab === 'categories'" class="rounded-lg px-4 py-2 text-sm font-medium" :class="activeTab === 'categories' ? 'bg-blue-50 text-blue-700' : 'text-slate-600 hover:bg-slate-50'" @click="activeTab = 'categories'">Categories</button>
        <button type="button" :aria-pressed="activeTab === 'subcategories'" class="rounded-lg px-4 py-2 text-sm font-medium" :class="activeTab === 'subcategories' ? 'bg-blue-50 text-blue-700' : 'text-slate-600 hover:bg-slate-50'" @click="activeTab = 'subcategories'">Subcategories</button>
      </div>
      <div class="flex items-center gap-2">
        <label for="category-status" class="sr-only">Filter status</label><select id="category-status" v-model="status" class="rounded-lg border border-slate-300 px-3 py-2 text-sm"><option value="all">All statuses</option><option value="active">Active</option><option value="inactive">Inactive</option></select>
        <button aria-label="Refresh categories" class="rounded-lg p-2 text-slate-500 hover:bg-slate-100" :disabled="loading" @click="load"><RefreshCw :size="17" :class="loading ? 'animate-spin' : ''" /></button>
      </div>
    </div>

    <div class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
      <div class="overflow-x-auto">
        <table v-if="activeTab === 'categories'" class="w-full min-w-[720px] text-left text-sm">
          <caption class="sr-only">Item categories</caption><thead class="bg-slate-50 text-xs uppercase tracking-wide text-slate-500"><tr><th scope="col" class="px-5 py-3">Category</th><th scope="col" class="px-5 py-3">Code</th><th scope="col" class="px-5 py-3">Branches</th><th scope="col" class="px-5 py-3">Subcategories</th><th scope="col" class="px-5 py-3">Status</th><th scope="col" class="px-5 py-3 text-right">Actions</th></tr></thead>
          <tbody class="divide-y divide-slate-100"><tr v-if="loading"><td colspan="6" class="px-5 py-12 text-center text-slate-500">Loading categories…</td></tr><tr v-else-if="!visibleCategories.length"><td colspan="6" class="px-5 py-12 text-center text-slate-500">No categories found.</td></tr><tr v-for="category in visibleCategories" v-else :key="category.id" class="hover:bg-slate-50"><td class="px-5 py-4 font-medium text-slate-800">{{ category.name }}</td><td class="px-5 py-4 text-slate-600">{{ category.code }}</td><td class="px-5 py-4 text-slate-600">{{ category.branches.map((branch) => branch.name).join(', ') || '—' }}</td><td class="px-5 py-4 text-slate-600">{{ subcategories.filter((subcategory) => subcategory.category_id === category.id).length }}</td><td class="px-5 py-4"><span class="rounded-full px-2.5 py-1 text-xs font-medium" :class="category.is_active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'">{{ category.is_active ? 'Active' : 'Inactive' }}</span></td><td class="px-5 py-4"><div class="flex justify-end gap-2"><button class="rounded-md p-2 text-blue-700 hover:bg-blue-50" :aria-label="`Edit ${category.name}`" @click="openEdit('category', category)"><Pencil :size="17" /></button><button class="rounded-md p-2 text-slate-600 hover:bg-slate-100" :aria-label="`${category.is_active ? 'Deactivate' : 'Activate'} ${category.name}`" @click="toggleActive('category', category)"><Archive :size="17" /></button></div></td></tr></tbody>
        </table>
        <table v-else class="w-full min-w-[680px] text-left text-sm">
          <caption class="sr-only">Item subcategories</caption><thead class="bg-slate-50 text-xs uppercase tracking-wide text-slate-500"><tr><th scope="col" class="px-5 py-3">Subcategory</th><th scope="col" class="px-5 py-3">Category</th><th scope="col" class="px-5 py-3">Status</th><th scope="col" class="px-5 py-3 text-right">Actions</th></tr></thead>
          <tbody class="divide-y divide-slate-100"><tr v-if="loading"><td colspan="4" class="px-5 py-12 text-center text-slate-500">Loading subcategories…</td></tr><tr v-else-if="!visibleSubcategories.length"><td colspan="4" class="px-5 py-12 text-center text-slate-500">No subcategories found.</td></tr><tr v-for="subcategory in visibleSubcategories" v-else :key="subcategory.id" class="hover:bg-slate-50"><td class="px-5 py-4"><div class="flex items-center gap-2 font-medium text-slate-800"><FolderTree :size="16" class="text-slate-400" />{{ subcategory.name }}</div></td><td class="px-5 py-4 text-slate-600">{{ subcategory.category_name }}</td><td class="px-5 py-4"><span class="rounded-full px-2.5 py-1 text-xs font-medium" :class="subcategory.is_active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'">{{ subcategory.is_active ? 'Active' : 'Inactive' }}</span></td><td class="px-5 py-4"><div class="flex justify-end gap-2"><button class="rounded-md p-2 text-blue-700 hover:bg-blue-50" :aria-label="`Edit ${subcategory.name}`" @click="openEdit('subcategory', subcategory)"><Pencil :size="17" /></button><button class="rounded-md p-2 text-slate-600 hover:bg-slate-100" :aria-label="`${subcategory.is_active ? 'Deactivate' : 'Activate'} ${subcategory.name}`" @click="toggleActive('subcategory', subcategory)"><Archive :size="17" /></button></div></td></tr></tbody>
        </table>
      </div>
    </div>

    <div v-if="editor" class="fixed inset-0 z-50 flex items-center justify-center overflow-y-auto bg-slate-950/50 p-4" @click.self="!saving && (editor = '')">
      <section role="dialog" aria-modal="true" aria-labelledby="category-dialog-title" class="my-auto w-full max-w-xl rounded-xl bg-white shadow-xl">
        <header class="flex items-start justify-between border-b border-slate-200 px-6 py-5"><div><h2 id="category-dialog-title" class="text-lg font-semibold text-slate-800">{{ editing ? 'Edit' : 'Add' }} {{ editor === 'category' ? 'category' : 'subcategory' }}</h2><p class="mt-1 text-sm text-slate-500">{{ editor === 'category' ? 'Categories are shared with POS and assigned to branches.' : 'Choose the parent category for this subcategory.' }}</p></div><button class="rounded-lg p-2 text-slate-500 hover:bg-slate-100" :disabled="saving" aria-label="Close" @click="editor = ''"><X :size="19" /></button></header>
        <form @submit.prevent="save"><div class="grid gap-4 p-6 sm:grid-cols-2">
          <div v-if="formError" role="alert" class="sm:col-span-2 rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ formError }}</div>
          <label class="space-y-1.5 text-sm font-medium text-slate-700 sm:col-span-2">{{ editor === 'category' ? 'Category' : 'Subcategory' }} name <span class="text-red-600">*</span><input v-model.trim="form.name" required maxlength="255" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 font-normal" /></label>
          <template v-if="editor === 'category'">
            <label class="space-y-1.5 text-sm font-medium text-slate-700">Display order<input v-model.number="form.sort_order" type="number" min="0" step="1" class="w-full rounded-lg border border-slate-300 px-3 py-2.5 font-normal" /></label>
            <fieldset class="space-y-2 sm:col-span-2"><legend class="text-sm font-medium text-slate-700">Available branches <span class="text-red-600">*</span></legend><div v-if="!branches.length" class="rounded-lg bg-amber-50 p-3 text-sm text-amber-800">No active branches are available.</div><div v-else class="grid max-h-48 gap-2 overflow-y-auto rounded-lg border border-slate-200 p-3 sm:grid-cols-2"><label v-for="branch in branches" :key="branch.id" class="flex min-h-10 items-center gap-2 text-sm text-slate-700"><input v-model="form.branch_ids" type="checkbox" :value="branch.id" class="h-4 w-4 rounded border-slate-300" />{{ branch.name }} <span class="text-xs text-slate-400">{{ branch.code }}</span></label></div></fieldset>
          </template>
          <label v-else class="space-y-1.5 text-sm font-medium text-slate-700 sm:col-span-2">Parent category <span class="text-red-600">*</span><select v-model="form.category_id" required class="w-full rounded-lg border border-slate-300 px-3 py-2.5 font-normal"><option value="" disabled>Select a category</option><option v-for="category in activeCategories" :key="category.id" :value="String(category.id)">{{ category.name }}</option></select></label>
        </div><footer class="flex justify-end gap-3 border-t border-slate-200 px-6 py-4"><button type="button" class="rounded-lg border border-slate-300 px-4 py-2 text-sm" :disabled="saving" @click="editor = ''">Cancel</button><button type="submit" class="rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white disabled:opacity-60" :disabled="saving || (editor === 'category' && !form.branch_ids.length)">{{ saving ? 'Saving…' : 'Save' }}</button></footer></form>
      </section>
    </div>
  </section>
</template>
