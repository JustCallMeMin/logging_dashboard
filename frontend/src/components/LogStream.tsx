import { useEffect, useRef } from 'react'
import { LogEntry } from '../App'
import './LogStream.css'

interface LogStreamProps {
  logs: LogEntry[]
  setLogs: (logs: LogEntry[]) => void
  serviceFilter: string
  levelFilter: string
  maxLogs: number
}

function LogStream({
  logs,
  setLogs,
  serviceFilter,
  levelFilter,
  maxLogs,
}: LogStreamProps) {
  const wsRef = useRef<WebSocket | null>(null)
  const containerRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    let url = 'ws://localhost:8080/api/v1/logs/stream'
    const params = new URLSearchParams()
    if (serviceFilter) params.append('service', serviceFilter)
    if (levelFilter) params.append('level', levelFilter)
    if (params.toString()) url += '?' + params.toString()

    const ws = new WebSocket(url)
    wsRef.current = ws

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        if (data.type === 'ping') return

        const newLog: LogEntry = data
        setLogs((prev) => {
          const updated = [newLog, ...prev]
          return updated.slice(0, maxLogs)
        })
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error)
      }
    }

    ws.onerror = (error) => {
      console.error('WebSocket error:', error)
    }

    ws.onclose = () => {
      console.log('WebSocket closed, reconnecting...')
      setTimeout(() => {
        if (wsRef.current?.readyState === WebSocket.CLOSED) {
          const newWs = new WebSocket(url)
          wsRef.current = newWs
        }
      }, 3000)
    }

    return () => {
      if (wsRef.current) {
        wsRef.current.close()
      }
    }
  }, [serviceFilter, levelFilter, setLogs, maxLogs])

  useEffect(() => {
    if (containerRef.current) {
      containerRef.current.scrollTop = 0
    }
  }, [logs])

  const getLevelClass = (level: string) => {
    switch (level.toLowerCase()) {
      case 'error':
        return 'log-entry-error'
      case 'warn':
        return 'log-entry-warn'
      case 'info':
        return 'log-entry-info'
      case 'debug':
        return 'log-entry-debug'
      default:
        return ''
    }
  }

  const filteredLogs = logs.filter((log) => {
    if (serviceFilter && log.service.toLowerCase() !== serviceFilter.toLowerCase()) {
      return false
    }
    if (levelFilter && log.level.toLowerCase() !== levelFilter.toLowerCase()) {
      return false
    }
    return true
  })

  return (
    <div className="log-stream">
      <div className="log-stream-header">
        <h3>Live Log Stream</h3>
        <span className="log-count">
          {filteredLogs.length} / {logs.length} logs
          {(serviceFilter || levelFilter) && (
            <span className="filter-indicator"> (filtered)</span>
          )}
        </span>
      </div>
      <div className="log-stream-container" ref={containerRef}>
        {filteredLogs.length === 0 && logs.length > 0 ? (
          <div className="no-logs">
            No logs match the current filter. {logs.length} log(s) hidden.
            {(serviceFilter || levelFilter) && (
              <button 
                onClick={() => {
                  setLogs([])
                }}
                style={{ marginTop: '1rem', padding: '0.5rem 1rem', cursor: 'pointer' }}
              >
                Clear All Logs
              </button>
            )}
          </div>
        ) : filteredLogs.length === 0 ? (
          <div className="no-logs">No logs received yet. Submit a log to start streaming.</div>
        ) : (
          filteredLogs.map((log) => (
            <div key={log.id} className={`log-entry ${getLevelClass(log.level)}`}>
              <div className="log-header">
                <span className="log-timestamp">
                  {new Date(log.timestamp).toLocaleTimeString()}
                </span>
                <span className={`log-level log-level-${log.level}`}>
                  {log.level.toUpperCase()}
                </span>
                <span className="log-service">{log.service}</span>
              </div>
              <div className="log-message">{log.message}</div>
              {log.metadata && Object.keys(log.metadata).length > 0 && (
                <div className="log-metadata">
                  {Object.entries(log.metadata).map(([key, value]) => (
                    <span key={key} className="metadata-item">
                      {key}: {value}
                    </span>
                  ))}
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  )
}

export default LogStream

