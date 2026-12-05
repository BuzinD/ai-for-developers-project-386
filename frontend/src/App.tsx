import BookingCatalog from './BookingCatalog'

const bookingPath = '/booking'

export default function App() {
  const isBookingPage = window.location.pathname === bookingPath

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
