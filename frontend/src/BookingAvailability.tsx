import { useEffect, useState, type SubmitEvent } from 'react'
import { api } from './api/client'
import {
  ResponseError,
  type Availability,
  type Booking,
  type ErrorResponse,
  type Slot,
} from './api/generated'

type AvailabilityState =
  | { status: 'loading' }
  | { status: 'ready'; calendar: Availability; eventTypeName: string }
  | { status: 'not-found' }
  | { status: 'error' }

type BookingState =
  | { status: 'editing' }
  | { status: 'submitting' }
  | { status: 'refreshing'; message: string }
  | { status: 'error'; message: string; refreshFailed?: boolean }
  | { status: 'confirmed'; booking: Booking }

const shortDateFormat = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'UTC',
  weekday: 'short',
  day: 'numeric',
  month: 'short',
})

export default function BookingAvailability({ eventTypeId }: { eventTypeId: string }) {
  const [state, setState] = useState<AvailabilityState>({ status: 'loading' })

  useEffect(() => {
    const request = new AbortController()
    const options = { signal: request.signal }

    void Promise.all([api.getAvailability({ eventTypeId }, options), api.listEventTypes(options)])
      .then(([calendar, { items }]) => {
        if (request.signal.aborted) return
        const eventType = items.find(({ id }) => id === eventTypeId)
        setState({ status: 'ready', calendar, eventTypeName: eventType?.name ?? eventTypeId })
      })
      .catch((error: unknown) => {
        if (request.signal.aborted) return
        if (error instanceof ResponseError && error.response.status === 404) {
          setState({ status: 'not-found' })
        } else {
          setState({ status: 'error' })
        }
      })

    return () => request.abort()
  }, [eventTypeId])

  if (state.status === 'loading') {
    return <p role="status">Загружаем свободные слоты…</p>
  }
  if (state.status === 'not-found') {
    return <p role="alert">Тип встречи не найден.</p>
  }
  if (state.status === 'error') {
    return <p role="alert">Не удалось загрузить свободные слоты. Попробуйте обновить страницу.</p>
  }

  return (
    <section className="booking-calendar">
      <h2>{state.eventTypeName}</h2>
      <CalendarChoices initialCalendar={state.calendar} eventTypeId={eventTypeId} />
    </section>
  )
}

function CalendarChoices({
  initialCalendar,
  eventTypeId,
}: {
  initialCalendar: Availability
  eventTypeId: string
}) {
  const [calendar, setCalendar] = useState(initialCalendar)
  const [selection, setSelection] = useState<{ date: string; slot?: Slot }>()
  const [submission, setSubmission] = useState<BookingState>({ status: 'editing' })
  const day = calendar.days.find(({ date }) => date === selection?.date) ?? calendar.days[0]
  const slot = selection?.slot
  const busy = submission.status === 'submitting' || submission.status === 'refreshing'
  const refreshFailed = submission.status === 'error' && submission.refreshFailed
  const timeFormat = new Intl.DateTimeFormat('ru-RU', {
    timeZone: calendar.timeZone,
    hour: '2-digit',
    minute: '2-digit',
  })
  const dateFormat = new Intl.DateTimeFormat('ru-RU', {
    timeZone: calendar.timeZone,
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })

  function formatInterval({ startAt, endAt }: Slot) {
    return `${dateFormat.format(startAt)}, ${timeFormat.format(startAt)}–${timeFormat.format(endAt)} (МСК)`
  }

  async function refreshAvailability(message: string) {
    setSubmission({ status: 'refreshing', message })
    setSelection({ date: day.date })
    try {
      setCalendar(await api.getAvailability({ eventTypeId }))
      setSubmission({ status: 'error', message })
    } catch {
      setSubmission({ status: 'error', message, refreshFailed: true })
    }
  }

  async function bookSlot(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!slot || busy) return

    const data = new FormData(event.currentTarget)
    setSubmission({ status: 'submitting' })
    try {
      const booking = await api.createBooking({
        createBookingInput: {
          eventTypeId,
          startAt: slot.startAt,
          guestName: String(data.get('guestName')),
          guestEmail: String(data.get('guestEmail')),
        },
      })
      setSubmission({ status: 'confirmed', booking })
    } catch (error) {
      const problem: ErrorResponse | null =
        error instanceof ResponseError ? await error.response.json().catch(() => null) : null
      const message =
        typeof problem?.message === 'string'
          ? problem.message
          : 'Не удалось подтвердить запись. Попробуйте ещё раз.'

      if (problem?.code === 'slot_conflict' || problem?.code === 'invalid_slot') {
        await refreshAvailability(message)
        return
      }
      setSubmission({ status: 'error', message })
    }
  }

  if (submission.status === 'confirmed') {
    return (
      <p role="status">
        Запись подтверждена. {submission.booking.eventTypeName},{' '}
        {formatInterval(submission.booking)}.
      </p>
    )
  }

  return (
    <>
      <p>Выберите дату и время по Москве.</p>
      <div className="calendar-choices" role="group" aria-label="Даты записи">
        {calendar.days.map(({ date }) => (
          <button
            className="calendar-choice"
            key={date}
            type="button"
            aria-pressed={date === day.date}
            disabled={busy || refreshFailed}
            onClick={() => {
              if (date !== day.date) setSelection({ date })
            }}
          >
            {shortDateFormat.format(new Date(`${date}T00:00:00Z`))}
          </button>
        ))}
      </div>
      <h3 id="free-slots">Свободные слоты</h3>
      <div className="calendar-choices" role="group" aria-labelledby="free-slots">
        {day.slots.map((availableSlot) => (
          <button
            className="calendar-choice"
            key={availableSlot.startAt.toISOString()}
            type="button"
            aria-pressed={slot === availableSlot}
            disabled={busy || refreshFailed}
            onClick={() => {
              setSelection({ date: day.date, slot: availableSlot })
              setSubmission({ status: 'editing' })
            }}
          >
            {timeFormat.format(availableSlot.startAt)}
          </button>
        ))}
        {day.slots.length === 0 && <p role="status">На этот день свободных слотов нет.</p>}
      </div>
      {slot && <p role="status">Выбранное время — {formatInterval(slot)}.</p>}
      <form className="booking-form" onSubmit={bookSlot}>
        <fieldset className="booking-fields" disabled={busy}>
          <label>
            Имя
            <input name="guestName" autoComplete="name" required />
          </label>
          <label>
            Email
            <input name="guestEmail" type="email" autoComplete="email" required />
          </label>
        </fieldset>
        {(submission.status === 'error' || submission.status === 'refreshing') && (
          <p role="alert">{submission.message}</p>
        )}
        {submission.status === 'error' && submission.refreshFailed ? (
          <button
            type="button"
            className="page-link"
            onClick={() => void refreshAvailability(submission.message)}
          >
            Повторить загрузку слотов
          </button>
        ) : (
          <button type="submit" className="page-link" disabled={busy || !slot}>
            {submission.status === 'submitting'
              ? 'Подтверждаем запись…'
              : submission.status === 'refreshing'
                ? 'Обновляем слоты…'
                : 'Подтвердить запись'}
          </button>
        )}
      </form>
    </>
  )
}
