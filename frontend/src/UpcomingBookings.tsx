import { useEffect, useState } from 'react'
import { api } from './api/client'
import type { UpcomingBooking } from './api/generated'
import { createCalendarFormatters } from './calendarTime'

type UpcomingBookingsState =
  | { status: 'loading' }
  | { status: 'ready'; items: UpcomingBooking[] }
  | { status: 'error' }

const { formatInterval } = createCalendarFormatters('Europe/Moscow')

export default function UpcomingBookings() {
  const [state, setState] = useState<UpcomingBookingsState>({ status: 'loading' })

  useEffect(() => {
    const request = new AbortController()

    void api
      .listUpcomingBookings({ signal: request.signal })
      .then(({ items }) => {
        if (!request.signal.aborted) setState({ status: 'ready', items })
      })
      .catch(() => {
        if (!request.signal.aborted) setState({ status: 'error' })
      })

    return () => request.abort()
  }, [])

  return (
    <>
      <h1>Предстоящие встречи</h1>
      {state.status === 'loading' && <p role="status">Загружаем предстоящие встречи…</p>}
      {state.status === 'error' && (
        <p role="alert">Не удалось загрузить встречи. Попробуйте обновить страницу.</p>
      )}
      {state.status === 'ready' &&
        (state.items.length === 0 ? (
          <p role="status">Предстоящих встреч нет</p>
        ) : (
          <ul className="upcoming-bookings" role="list">
            {state.items.map((booking) => (
              <li className="upcoming-booking" key={booking.id}>
                <h2>{booking.eventTypeName}</h2>
                <p>{formatInterval(booking)}</p>
                <dl>
                  <dt>Гость</dt>
                  <dd>{booking.guestName}</dd>
                  <dt>Email</dt>
                  <dd>{booking.guestEmail}</dd>
                </dl>
              </li>
            ))}
          </ul>
        ))}
    </>
  )
}
