import BookingCatalog from './BookingCatalog'
import CreateEventType from './CreateEventType'

const bookingPath = '/booking'

export default function App() {
  const path = window.location.pathname
  const isBookingPage = path === bookingPath

  if (path === '/admin/event-types/new') {
    return (
      <main className="page">
        <span className="calendar-mark" aria-hidden="true" />
        <CreateEventType />
      </main>
    )
  }

  return (
    <main className="page">
      <span className="calendar-mark" aria-hidden="true" />
      <h1>Запись на звонок</h1>
      {isBookingPage ? (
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
