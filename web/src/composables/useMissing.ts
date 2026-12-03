import { computed, nextTick, reactive, ref } from 'vue'

/**
 * What a form still needs before it can be sent, as each field's message, or `''` for a field
 * that has what it needs. The form's send button is never grayed out (components.md): sent too
 * soon, it shows each message beside its field, where the field's KitFormField takes it as
 * `error`, and the focus goes to the first field in error. The messages follow the fields from
 * then on, so each goes as its field is filled in, until `clear` hides them, as a form opened
 * afresh does.
 *
 *     const missing = useMissing(() => ({ name: name.value.trim() ? '' : 'Give it a name.' }))
 *     <KitFormField v-slot="field" label="Name" :error="missing.errors.name" required>
 *     function save() { if (!missing.check()) return; … }
 */
export function useMissing<K extends string>(needs: () => Record<K, string>) {
  const shown = ref(false)
  const all = computed(needs)
  const errors = computed<Partial<Record<K, string>>>(() => (shown.value ? all.value : {}))

  /** Whether nothing is missing; when something is, it is shown, and its field focused. */
  function check(): boolean {
    shown.value = true
    if (Object.values<string>(all.value).every((message) => !message)) {
      return true
    }
    void nextTick(() => {
      // The field in the dialog on top, where a dialog is open; else in the page.
      const dialogs = document.querySelectorAll<HTMLElement>('[role="dialog"]')
      const within = dialogs[dialogs.length - 1] ?? document
      within.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
    })
    return false
  }

  function clear() {
    shown.value = false
  }

  return reactive({ errors, check, clear })
}
