import { afterEach, describe, expect, it } from 'vitest'
import { createApp, h, nextTick, ref, type App, type Ref } from 'vue'
import { createPinia } from 'pinia'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import { emptyBook } from '@/app/book'
import BookForm from '@/components/BookForm.vue'
import type { BookInput } from '@/types'

let app: App | undefined

afterEach(() => {
  app?.unmount()
  document.body.replaceChildren()
})

function mounted(over: Partial<BookInput>): Ref<BookInput> {
  const book = ref<BookInput>({ ...emptyBook(), ...over })
  app = createApp(() =>
    h(BookForm, { modelValue: book.value, 'onUpdate:modelValue': (v) => (book.value = v) }),
  )
  app.use(createPinia()).component('FontAwesomeIcon', FontAwesomeIcon)
  app.mount(document.body.appendChild(document.createElement('div')))
  return book
}

/** The number box under a label. */
function box(label: string): HTMLInputElement {
  const found = [...document.querySelectorAll('label')].find((l) => l.textContent.trim() === label)
  return document.querySelector<HTMLInputElement>(`#${CSS.escape(found!.htmlFor)}`)!
}

/** Types over a box and leaves it, which is when a number is taken. */
async function type(input: HTMLInputElement, text: string) {
  input.focus()
  input.value = text
  input.dispatchEvent(new InputEvent('input', { bubbles: true }))
  input.blur()
  await nextTick()
}

describe('BookForm', () => {
  it('keeps an emptied count as 0, not known, which the server takes', async () => {
    const book = mounted({ pages: 320, readStatus: 'reading', currentPage: 41 })
    expect(box('Pages').value).toBe('320')
    await type(box('Pages'), '')
    await type(box('Page reached'), '')
    expect(book.value.pages).toBe(0)
    expect(book.value.currentPage).toBe(0)
  })

  it('keeps the fraction of an inch typed in a length, in whole millimeters', async () => {
    const book = mounted({})
    await type(box('Height, in'), '9.25')
    expect(box('Height, in').value).toBe('9.25')
    expect(book.value.heightMm).toBe(235)
  })

  it('shows a count not known as an empty box', () => {
    mounted({ pages: 0 })
    expect(box('Pages').value).toBe('')
  })
})
