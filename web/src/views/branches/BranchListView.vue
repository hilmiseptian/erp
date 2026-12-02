<script setup>
import { Building2, MapPin, Pencil, Power, Plus, RefreshCw, Search } from 'lucide-vue-next'
import BranchFormDialog from '@/components/branches/BranchFormDialog.vue'
import { useBranches } from '@/composables/useBranches'

const { branches, loading, saving, error, notice, searchInput, status, page, pagination, pageCount, dialog, editing, formError, form, load, openCreate, openEdit, save, toggleActive, applySearch } = useBranches()
</script>

<template>
  <section class="space-y-6">
    <header class="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
      <div class="flex items-center gap-3"><Building2 :size="25" class="text-blue-600" aria-hidden="true" /><div><h1 class="text-2xl font-bold text-slate-800">Master Branches</h1><p class="text-sm text-slate-500">Manage branches for your company across ERP and POS.</p></div></div>
      <button type="button" class="inline-flex min-h-11 items-center justify-center gap-2 rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-blue-700" @click="openCreate"><Plus :size="18" />Add Branch</button>
    </header>

    <div v-if="notice" role="status" class="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{{ notice }}</div>
    <div v-if="error" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }} <button type="button" class="ml-2 underline" @click="load">Retry</button></div>

    <div role="search" class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
      <form action="/branches" method="get" class="grid gap-3 sm:grid-cols-[minmax(14rem,1fr)_12rem_auto]" @submit.prevent="applySearch">
        <label class="relative block"><span class="sr-only">Search branches</span><Search :size="17" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" aria-hidden="true" /><input v-model="searchInput" name="search" type="search" class="min-h-11 w-full rounded-lg border border-slate-300 py-2.5 pl-9 pr-3 text-sm" placeholder="Search name, code, city, or address" /></label>
        <label><span class="sr-only">Filter branch status</span><select v-model="status" name="status" class="min-h-11 w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm"><option value="all">All statuses</option><option value="active">Active</option><option value="inactive">Inactive</option></select></label>
        <button type="submit" class="min-h-11 rounded-lg border border-slate-300 px-4 py-2.5 text-sm font-medium hover:bg-slate-50">Search</button>
      </form>
    </div>

    <div class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
      <header class="flex items-center justify-between border-b border-slate-100 px-5 py-4"><div><h2 id="branch-table-title" class="font-semibold text-slate-800">Branch list</h2><p class="text-xs text-slate-500">{{ pagination.total }} branch(es)</p></div><button type="button" aria-label="Refresh branches" class="rounded-lg p-2 text-slate-500 hover:bg-slate-100" :disabled="loading" @click="load"><RefreshCw :size="17" :class="loading ? 'animate-spin' : ''" /></button></header>
      <div tabindex="0" role="region" aria-labelledby="branch-table-title" class="overflow-x-auto focus-visible:outline focus-visible:outline-2 focus-visible:outline-blue-600">
        <table class="w-full min-w-[760px] text-left text-sm">
          <caption class="sr-only">Branches for the current company</caption>
          <thead class="bg-slate-50 text-xs uppercase tracking-wide text-slate-500"><tr><th scope="col" class="px-5 py-3">Code</th><th scope="col" class="px-5 py-3">Branch</th><th scope="col" class="px-5 py-3">City</th><th scope="col" class="px-5 py-3">Address</th><th scope="col" class="px-5 py-3">Status</th><th scope="col" class="px-5 py-3 text-right">Actions</th></tr></thead>
          <tbody class="divide-y divide-slate-100"><tr v-if="loading"><td colspan="6" class="px-5 py-12 text-center text-slate-500">Loading branches…</td></tr><tr v-else-if="!branches.length"><td colspan="6" class="px-5 py-12 text-center text-slate-500">No branches found.</td></tr><tr v-for="branch in branches" v-else :key="branch.id" class="hover:bg-slate-50"><td class="px-5 py-4 font-medium text-slate-700">{{ branch.code }}</td><th scope="row" class="px-5 py-4 font-medium text-slate-800">{{ branch.name }}</th><td class="px-5 py-4 text-slate-600"><span class="inline-flex items-center gap-1.5"><MapPin :size="15" class="text-slate-400" aria-hidden="true" />{{ branch.city || '—' }}</span></td><td class="px-5 py-4 text-slate-600">{{ branch.address || '—' }}</td><td class="px-5 py-4"><span class="rounded-full px-2.5 py-1 text-xs font-medium" :class="branch.is_active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'">{{ branch.is_active ? 'Active' : 'Inactive' }}</span></td><td class="px-5 py-4"><div class="flex justify-end gap-2"><button type="button" class="min-h-10 min-w-10 rounded-lg p-2 text-slate-500 hover:bg-blue-50 hover:text-blue-700" :aria-label="`Edit ${branch.name}`" @click="openEdit(branch)"><Pencil :size="17" aria-hidden="true" /></button><button type="button" class="min-h-10 min-w-10 rounded-lg p-2 text-slate-500 hover:bg-slate-100 hover:text-slate-800" :aria-label="`${branch.is_active ? 'Deactivate' : 'Activate'} ${branch.name}`" @click="toggleActive(branch)"><Power :size="17" aria-hidden="true" /></button></div></td></tr></tbody>
        </table>
      </div>
      <footer class="flex items-center justify-between border-t border-slate-100 px-5 py-3 text-sm"><span class="text-slate-500">Page {{ page }} of {{ pageCount }}</span><div class="flex gap-2"><button type="button" class="min-h-10 rounded-md border border-slate-300 px-3 py-1.5 disabled:opacity-40" :disabled="page <= 1 || loading" @click="page--">Previous</button><button type="button" class="min-h-10 rounded-md border border-slate-300 px-3 py-1.5 disabled:opacity-40" :disabled="page >= pageCount || loading" @click="page++">Next</button></div></footer>
    </div>

    <BranchFormDialog :open="dialog" :editing="editing" :form="form" :saving="saving" :error="formError" @close="dialog = false" @save="save" />
  </section>
</template>
