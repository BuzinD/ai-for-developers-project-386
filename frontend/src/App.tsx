import { useEffect, useState } from 'react'
import { Configuration, DefaultApi } from './api/generated'

const api = new DefaultApi(new Configuration({ basePath: '' }))

const statusText = {
  loading: 'Проверяем доступность сервера…',
  available: 'Сервер доступен',
  unavailable: 'Не удалось связаться с сервером',
}

export default function App() {
  const [status, setStatus] = useState<keyof typeof statusText>('loading')

  useEffect(() => {
    const controller = new AbortController()

    void api
      .getHealth({ signal: controller.signal })
      .then(({ status }) => {
        if (!controller.signal.aborted) {
          setStatus(status === 'ok' ? 'available' : 'unavailable')
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setStatus('unavailable')
        }
      })

    return () => controller.abort()
  }, [])

  return (
    <main>
      <h1>Календарь звонков</h1>
      <p className="status" data-status={status} role="status">
        {statusText[status]}
      </p>
    </main>
  )
}
