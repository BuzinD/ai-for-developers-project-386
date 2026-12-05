import BookingAvailability from './BookingAvailability'
import BookingCatalog from './BookingCatalog'
import CreateEventType from './CreateEventType'
import UpcomingBookings from './UpcomingBookings'

const bookingPath = '/booking'
const createEventTypePath = '/admin/event-types/new'
const upcomingBookingsPath = '/admin/bookings'

export default function App() {
  return (
    <main className="page">
      <span className="calendar-mark" aria-hidden="true" />
      <PageContent path={window.location.pathname} />
    </main>
  )
}

function PageContent({ path }: { path: string }) {
  if (path === createEventTypePath) {
    return (
      <>
        <CreateEventType />
        <a className="page-secondary-link" href={upcomingBookingsPath}>
          Предстоящие встречи
        </a>
      </>
    )
  }

  if (path === upcomingBookingsPath) {
    return (
      <>
        <UpcomingBookings />
        <a className="page-secondary-link" href={createEventTypePath}>
          Создать тип встречи
        </a>
      </>
    )
  }

  const eventTypeId = readEventTypeId(path)
  return (
    <>
      <h1>Запись на звонок</h1>
      {eventTypeId ? (
        <>
          <BookingAvailability key={eventTypeId} eventTypeId={eventTypeId} />
          <a className="page-link" href={bookingPath}>
            К типам встреч
          </a>
        </>
      ) : path === bookingPath ? (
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
          <a className="page-secondary-link" href={upcomingBookingsPath}>
            Управление встречами
          </a>
        </>
      )}
    </>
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
