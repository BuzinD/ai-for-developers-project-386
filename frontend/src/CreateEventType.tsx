import { useState, type SubmitEvent } from 'react'
import { api } from './api/client'
import { ResponseError, type ErrorResponse } from './api/generated'
import './CreateEventType.css'

type FormState =
  | { status: 'editing' }
  | { status: 'saving' }
  | { status: 'error'; message: string }
  | { status: 'saved'; name: string }

async function saveErrorMessage(error: unknown) {
  if (error instanceof ResponseError) {
    const problem: ErrorResponse | null = await error.response.json().catch(() => null)
    if (typeof problem?.message === 'string') return problem.message
  }
  return 'Не удалось сохранить тип встречи. Попробуйте ещё раз.'
}

export default function CreateEventType() {
  const [state, setState] = useState<FormState>({ status: 'editing' })
  const isSaving = state.status === 'saving'

  async function saveEvent(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (isSaving) return

    const data = new FormData(event.currentTarget)
    setState({ status: 'saving' })
    try {
      const created = await api.createEventType({
        createEventTypeInput: {
          id: String(data.get('id')),
          name: String(data.get('name')),
          description: String(data.get('description')),
          durationMinutes: Number(data.get('durationMinutes')),
        },
      })
      setState({ status: 'saved', name: created.name })
    } catch (error) {
      setState({ status: 'error', message: await saveErrorMessage(error) })
    }
  }

  return (
    <>
      <h1>Создать тип встречи</h1>
      {state.status === 'saved' ? (
        <>
          <p role="status">Тип встречи «{state.name}» создан.</p>
          <a className="page-link" href="/booking">
            Открыть каталог
          </a>
        </>
      ) : (
        <form className="event-type-form" onSubmit={saveEvent}>
          <fieldset className="event-type-fields" disabled={isSaving}>
            <div className="event-type-field">
              <label htmlFor="event-type-id">Идентификатор</label>
              <input
                id="event-type-id"
                name="id"
                required
                maxLength={64}
                pattern="[a-z0-9]+(?:-[a-z0-9]+)*"
                aria-describedby="event-type-id-hint"
              />
              <span id="event-type-id-hint">
                Латинские строчные буквы, цифры и дефисы между ними.
              </span>
            </div>
            <div className="event-type-field">
              <label htmlFor="event-type-name">Название</label>
              <input id="event-type-name" name="name" required />
            </div>
            <div className="event-type-field">
              <label htmlFor="event-type-description">Описание</label>
              <textarea id="event-type-description" name="description" rows={3} required />
            </div>
            <div className="event-type-field">
              <label htmlFor="event-type-duration">Длительность, минуты</label>
              <input
                id="event-type-duration"
                name="durationMinutes"
                type="number"
                min={1}
                max={540}
                step={1}
                required
              />
            </div>
          </fieldset>
          {state.status === 'error' && <p role="alert">{state.message}</p>}
          <button type="submit" className="page-link event-type-submit" disabled={isSaving}>
            {isSaving ? 'Сохраняем…' : 'Сохранить тип встречи'}
          </button>
        </form>
      )}
    </>
  )
}
