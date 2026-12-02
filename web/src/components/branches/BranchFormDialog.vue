<script setup>
import { nextTick, ref, watch } from 'vue'
import { X } from 'lucide-vue-next'

const props = defineProps({ open: Boolean, editing: Object, form: Object, saving: Boolean, error: String })
defineEmits(['close', 'save'])
const dialogElement = ref(null)

watch(() => props.open, async (isOpen) => {
  await nextTick()
  if (isOpen && dialogElement.value && !dialogElement.value.open) dialogElement.value.showModal()
  if (!isOpen && dialogElement.value?.open) dialogElement.value.close()
}, { immediate: true })
</script>

<template>
  <dialog ref="dialogElement" v-show="open" class="fixed inset-0 z-50 m-0 flex h-full w-full items-center justify-center overflow-y-auto border-0 bg-slate-950/50 p-4 backdrop:bg-transparent" aria-labelledby="branch-dialog-title" @click.self="!saving && $emit('close')" @cancel.prevent="!saving && $emit('close')">
    <section class="my-auto max-h-[92vh] w-full max-w-xl overflow-y-auto rounded-xl bg-white shadow-xl">
      <header class="flex items-start justify-between border-b border-slate-200 px-6 py-5">
        <div><h2 id="branch-dialog-title" class="text-lg font-semibold text-slate-800">{{ editing ? 'Edit Branch' : 'Add Branch' }}</h2><p class="mt-1 text-sm text-slate-500">Branch records are shared with POS.</p></div>
        <button type="button" aria-label="Close" class="rounded-lg p-2 text-slate-500 hover:bg-slate-100" :disabled="saving" @click="$emit('close')"><X :size="19" /></button>
      </header>
      <form aria-labelledby="branch-dialog-title" @submit.prevent="$emit('save')">
        <div class="grid gap-4 p-6 sm:grid-cols-2">
          <div v-if="error" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 sm:col-span-2">{{ error }}</div>
          <label class="space-y-1.5 text-sm font-medium text-slate-700 sm:col-span-2">Branch name <span class="text-red-600">*</span><input v-model.trim="form.name" name="name" required maxlength="255" autocomplete="organization" class="min-h-11 w-full rounded-lg border border-slate-300 px-3 py-2.5 font-normal" /></label>
          <label class="space-y-1.5 text-sm font-medium text-slate-700">City<input v-model.trim="form.city" name="city" maxlength="255" autocomplete="address-level2" class="min-h-11 w-full rounded-lg border border-slate-300 px-3 py-2.5 font-normal" /></label>
          <label class="space-y-1.5 text-sm font-medium text-slate-700">Address<input v-model.trim="form.address" name="address" maxlength="255" autocomplete="street-address" class="min-h-11 w-full rounded-lg border border-slate-300 px-3 py-2.5 font-normal" /></label>
          <p v-if="editing" class="text-xs text-slate-500 sm:col-span-2">Branch code <strong class="font-semibold text-slate-700">{{ editing.code }}</strong> is generated automatically and cannot be changed.</p>
          <p v-else class="text-xs text-slate-500 sm:col-span-2">A globally unique branch code will be generated when this branch is saved.</p>
        </div>
        <footer class="flex justify-end gap-3 border-t border-slate-200 px-6 py-4">
          <button type="button" class="min-h-10 rounded-lg border border-slate-300 px-4 py-2 text-sm" :disabled="saving" @click="$emit('close')">Cancel</button>
          <button type="submit" class="min-h-10 rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white disabled:opacity-60" :disabled="saving">{{ saving ? 'Saving…' : editing ? 'Save changes' : 'Create branch' }}</button>
        </footer>
      </form>
    </section>
  </dialog>
</template>
