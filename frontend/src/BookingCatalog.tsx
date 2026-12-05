import { useEffect, useState } from 'react'
import { api } from './api/client'
import type { EventType } from './api/generated'

type CatalogState =
  | { status: 'loading' }
  | { status: 'ready'; items: EventType[] }
  | { status: 'error' }

const durationFormat = new Intl.NumberFormat('ru', {
  style: 'unit',
  unit: 'minute',
  unitDisplay: 'long',
})

export default function BookingCatalog() {
  const [catalog, setCatalog] = useState<CatalogState>({ status: 'loading' })

  useEffect(() => {
    const request = new AbortController()
    void api
      .listEventTypes({ signal: request.signal })
      .then(({ items }) => {
        if (!request.signal.aborted) setCatalog({ status: 'ready', items })
      })
      .catch(() => {
        if (!request.signal.aborted) setCatalog({ status: 'error' })
      })

    return () => request.abort()
  }, [])

  if (catalog.status === 'loading') {
    return <p role="status">Загружаем типы встреч…</p>
  }
  if (catalog.status === 'error') {
    return <p role="alert">Не удалось загрузить типы встреч. Попробуйте обновить страницу.</p>
  }
  if (catalog.items.length === 0) {
    return <p role="status">Доступных типов встреч пока нет.</p>
  }

  return (
    <ul className="event-types" aria-label="Типы встреч">
      {catalog.items.map((eventType) => (
        <li className="event-type" key={eventType.id}>
          <a
            href={`/booking/${encodeURIComponent(eventType.id)}`}
            aria-labelledby={`event-type-${eventType.id}`}
          >
            <h2 id={`event-type-${eventType.id}`}>{eventType.name}</h2>
            <p>{eventType.description}</p>
            <span className="event-type-duration">
              {durationFormat.format(eventType.durationMinutes)}
            </span>
          </a>
        </li>
      ))}
    </ul>
  )
}
