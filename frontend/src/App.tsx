const bookingPath = '/booking'

const homePage = {
  description: 'Выберите тип встречи и удобное время для звонка. Регистрация не нужна.',
  linkText: 'Записаться на звонок',
  linkHref: bookingPath,
}

const bookingPage = {
  description: 'Онлайн-запись пока недоступна',
  linkText: 'На главную',
  linkHref: '/',
}

export default function App() {
  const page = window.location.pathname === bookingPath ? bookingPage : homePage

  return (
    <main className="page">
      <span className="calendar-mark" aria-hidden="true" />
      <h1>Запись на звонок</h1>
      <p>{page.description}</p>
      <a className="page-link" href={page.linkHref}>
        {page.linkText}
      </a>
    </main>
  )
}
