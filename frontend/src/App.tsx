import BookingAvailability from './BookingAvailability'
import BookingCatalog from './BookingCatalog'

const bookingPath = '/booking'

export default function App() {
  const isBookingPage = window.location.pathname === bookingPath
  const eventTypeId = readEventTypeId(window.location.pathname)

  return (
    <main className="page">
      <span className="calendar-mark" aria-hidden="true" />
      <h1>Запись на звонок</h1>
      {eventTypeId ? (
        <>
          <BookingAvailability key={eventTypeId} eventTypeId={eventTypeId} />
          <a className="page-link" href={bookingPath}>
            К типам встреч
          </a>
        </>
      ) : isBookingPage ? (
        <>
          <BookingCatalog />
          <a className="page-link" href="/">
            На главную
          </a>
        </>
      ) : (
        <>
          <p>Выберите тип встречи и удобное время для звонка. Регистрация не нужна.</p>
          <a className="page-link" href={bookingPath}>
            Записаться на звонок
          </a>
        </>
      )}
    </main>
  )
}

function readEventTypeId(pathname: string) {
  const segment = /^\/booking\/([^/]+)\/?$/.exec(pathname)?.[1]
  if (!segment) return
  try {
    return decodeURIComponent(segment)
  } catch {
    return segment
  }
}
