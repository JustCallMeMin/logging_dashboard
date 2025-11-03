import { useState } from 'react'
import axios from 'axios'
import './LogSubmitter.css'

function LogSubmitter() {
  const [level, setLevel] = useState('info')
  const [service, setService] = useState('')
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!service || !message) return

    setLoading(true)
    try {
      await axios.post('http://localhost:8080/api/v1/logs', {
        level,
        service,
        message,
      })
      setMessage('')
    } catch (error) {
      console.error('Failed to submit log:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="log-submitter">
      <h3>Submit Log</h3>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>Service:</label>
          <input
            type="text"
            value={service}
            onChange={(e) => setService(e.target.value)}
            placeholder="service-name"
            required
          />
        </div>
        <div className="form-group">
          <label>Level:</label>
          <select value={level} onChange={(e) => setLevel(e.target.value)}>
            <option value="debug">Debug</option>
            <option value="info">Info</option>
            <option value="warn">Warn</option>
            <option value="error">Error</option>
          </select>
        </div>
        <div className="form-group">
          <label>Message:</label>
          <textarea
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            placeholder="Log message..."
            required
            rows={4}
          />
        </div>
        <button type="submit" disabled={loading}>
          {loading ? 'Submitting...' : 'Submit Log'}
        </button>
      </form>
    </div>
  )
}

export default LogSubmitter

