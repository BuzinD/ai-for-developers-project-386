import { useEffect, useState } from 'react'
import { api } from './api/client'
import { ResponseError, type Availability, type Slot } from './api/generated'

type AvailabilityState =
  | { status: 'loading' }
  | { status: 'ready'; calendar: Availability; eventTypeName: string }
  | { status: 'not-found' }
  | { status: 'error' }

const shortDateFormat = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'UTC',
  weekday: 'short',
  day: 'numeric',
  month: 'short',
})

const longDateFormat = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'UTC',
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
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
      <p>Выберите дату и время по Москве.</p>
      <CalendarChoices calendar={state.calendar} />
    </section>
  )
}

function CalendarChoices({ calendar }: { calendar: Availability }) {
  const [selection, setSelection] = useState<{ date: string; slot?: Slot }>()
  const day = calendar.days.find(({ date }) => date === selection?.date) ?? calendar.days[0]
  const slot = selection?.slot
  const timeFormat = new Intl.DateTimeFormat('ru-RU', {
    timeZone: calendar.timeZone,
    hour: '2-digit',
    minute: '2-digit',
  })

  return (
    <>
      <div className="calendar-choices" role="group" aria-label="Даты записи">
        {calendar.days.map(({ date }) => (
          <button
            className="calendar-choice"
            key={date}
            type="button"
            aria-pressed={date === day.date}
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
            onClick={() => setSelection({ date: day.date, slot: availableSlot })}
          >
            {timeFormat.format(availableSlot.startAt)}
          </button>
        ))}
        {day.slots.length === 0 && <p role="status">На этот день свободных слотов нет.</p>}
      </div>
      {slot && (
        <p role="status">
          Выбранное время — {longDateFormat.format(new Date(`${day.date}T00:00:00Z`))},{' '}
          {timeFormat.format(slot.startAt)}–{timeFormat.format(slot.endAt)} (МСК).
        </p>
      )}
    </>
  )
}
