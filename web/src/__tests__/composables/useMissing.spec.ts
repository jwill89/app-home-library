import { afterEach, describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'
import { useMissing } from '@/composables/useMissing'

afterEach(() => {
  document.body.innerHTML = ''
})

/** A form needing a name, its message empty once the name is typed. */
function nameForm() {
  const name = ref('')
  const missing = useMissing(() => ({ name: name.value.trim() ? '' : 'Give it a name.' }))
  return { name, missing }
}

describe('useMissing', () => {
  it('lets a form with all it needs be sent', () => {
    const { name, missing } = nameForm()
    name.value = 'Fiction'
    expect(missing.check()).toBe(true)
    expect(missing.errors.name).toBe('')
  })

  it('shows nothing until the form is sent', () => {
    const { missing } = nameForm()
    expect(missing.errors.name).toBeUndefined()
  })

  it('refuses a form sent too soon, and shows what it lacks', () => {
    const { missing } = nameForm()
    expect(missing.check()).toBe(false)
    expect(missing.errors.name).toBe('Give it a name.')
  })

  it('follows the field once shown, and hides again when cleared', () => {
    const { name, missing } = nameForm()
    missing.check()
    name.value = 'Fiction'
    expect(missing.errors.name).toBe('')
    name.value = ''
    expect(missing.errors.name).toBe('Give it a name.')
    missing.clear()
    expect(missing.errors.name).toBeUndefined()
  })

  it('focuses the first field in error, in the dialog on top', async () => {
    document.body.innerHTML = `
      <input id="page" aria-invalid="true">
      <div role="dialog"><input id="under" aria-invalid="true"></div>
      <div role="dialog"><input id="fine"><input id="top" aria-invalid="true"></div>`
    const { missing } = nameForm()
    missing.check()
    await nextTick()
    expect(document.activeElement?.id).toBe('top')
  })

  it('focuses the first field in error in the page when no dialog is open', async () => {
    document.body.innerHTML = '<input id="fine"><input id="page" aria-invalid="true">'
    const { missing } = nameForm()
    missing.check()
    await nextTick()
    expect(document.activeElement?.id).toBe('page')
  })
})
