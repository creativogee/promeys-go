# Phase 7: Engineering / Auditor / Executive with Real-Time SSE

**Goal**: Build the Engineering workspace with real-time system monitoring, SSE-based live updates, Global Audit Console, and Executive KPI Dashboard.

**Dependencies**: Phases 1-6 must be complete.

---

## Overview

This phase focuses on real-time operational visibility. Engineering/SRE teams need live system health monitoring, auditors need comprehensive audit trails with export capabilities, and executives need high-level KPIs with real-time updates.

**Key Focus: Server-Sent Events (SSE) for Real-Time Updates**

---

## Workstream A: SSE Framework + Real-Time Infrastructure

### A1. SSE Client Architecture
```typescript
// lib/sse/SSEManager.ts
- Single SSE connection per user session
- Channel-based message routing
- Automatic reconnection with exponential backoff
- Heartbeat/ping-pong for connection health
- Message deduplication
```

### A2. React Hooks for SSE
```typescript
// hooks/useSSE.ts
- useSSEChannel(channel: string, handler: (data) => void)
- useSystemHealth() - Real-time health metrics
- useQueueMetrics() - Live queue depths
- useAuditStream() - Live audit events
- useKPIStream() - Live KPI updates
```

### A3. Backend SSE Endpoints (promeys-go)
```
GET /api/v1/sse/connect - Establish SSE connection
GET /api/v1/sse/subscribe?channels=health,queues,kpi - Subscribe to channels
GET /api/v1/sse/unsubscribe?channels=... - Unsubscribe
```

### A4. Channel Definitions
- `system:health` - Health check results, error rates
- `queues:metrics` - Queue depths, processing rates, lag
- `audit:events` - New audit log entries
- `kpi:updates` - KPI metric changes
- `alerts:system` - System alerts, warnings
- `transactions:flow` - Transaction throughput (aggregate)

---

## Workstream B: Engineering Workspace - System Health Board

### B1. Health Dashboard (Real-Time)
- **Service Grid**: All services with live status
  - API servers (instances, CPU, memory)
  - Database (connections, query time, replication lag)
  - Redis (memory usage, hit rate)
  - Kafka (topic depths, consumer lag)
  - Workers (queue processing rates)
- **Status Indicators**: Green/Yellow/Red with pulse animation
- **Error Rate Graphs**: Live updating charts (last 1h, 6h, 24h)
- **Latency Percentiles**: p50, p95, p99 with sparklines

### B2. Live Metrics Charts (SSE-Powered)
- Transaction throughput (TPS) - updates every second
- API response times - live histogram
- Database connection pool - live gauge
- Memory usage by service - live stacked area
- Error rate by endpoint - live line chart

### B3. Alert Console
- Real-time alert feed (SSE channel: `alerts:system`)
- Severity: INFO, WARNING, CRITICAL
- Auto-dismiss after resolution
- Sound notifications for critical
- Acknowledge/Resolve actions

### B4. Deployment Status
- Current version by service
- Last deployment time
- Deployment history
- Rollback capability (maker-checker)

---

## Workstream C: Queue & Outbox Monitor (Real-Time)

### C1. Queue Depth Monitor (SSE)
- Live queue depth for all queues:
  - `outbox` - Pending outbox messages
  - `notification:email` - Email queue
  - `notification:sms` - SMS queue
  - `kafka:producer` - Kafka producer queue
- Visual indicators: Normal (green), Warning (yellow), Critical (red)
- Processing rate: messages/second
- Consumer lag for Kafka topics

### C2. Outbox Inspector
- List of pending outbox messages
- Filters: Status (pending, processing, failed), Topic, Date
- Retry failed messages (maker-checker)
- Message preview (JSON)
- Poison message detection

### C3. Kafka Topic Monitor
- Topic list with partitions
- Consumer group lag visualization
- Message rate in/out
- Partition rebalancing status

### C4. Webhook Replay
- Failed webhook log
- Replay with idempotency key
- Bulk replay capability
- Webhook delivery status

---

## Workstream D: Global Audit Console (Auditor Workspace)

### D1. Real-Time Audit Stream
- Live feed of all audit events (SSE channel: `audit:events`)
- Actor, Action, Target, Timestamp
- Filter by: Module, Action type, User, Date range
- Pause/Resume stream
- Export current view

### D2. Audit Search & Filter
- Full-text search across all audit fields
- Advanced filters:
  - Date/time range
  - Actor (user)
  - Target type and ID
  - Action type
  - IP address
  - Session ID
- Saved searches

### D3. Audit Detail View
- Complete audit record with:
  - Actor details (who)
  - Action details (what)
  - Target details (on what)
  - Before/After state (JSON diff)
  - Context (IP, User-Agent, Session, Request ID)
  - Reason code and text
- Related audit events chain

### D4. Audit Exports (Auditor)
- Export filtered results:
  - PDF with watermarks (username, timestamp)
  - CSV for analysis
  - JSON for integration
- Scheduled exports
- Tamper-evident exports (hash signatures)

### D5. Compliance Reports
- User activity summary
- Privileged actions report
- Failed login attempts
- Data access report (PII touch)
- Maker-checker decision report

---

## Workstream E: Executive KPI Dashboard (Real-Time)

### E1. Real-Time KPI Cards (SSE-Powered)
- **GMV (Gross Merchandise Value)**: Today, vs yesterday, vs last week
- **Transaction Count**: Live counter with trend
- **Active Users**: Currently active, new today
- **Revenue**: Fee revenue today vs target
- **System Health**: Uptime percentage (last 30 days)

### E2. Live Charts
- **Revenue Chart**: Hourly breakdown with comparison
- **User Growth**: Cumulative vs new signups
- **Transaction Volume**: By type, by channel
- **Geographic Distribution**: Map view of transactions
- **Top Customers**: By volume (PII masked)

### E3. Business Health Indicators
- Daily active users (DAU)
- Monthly active users (MAU)
- Customer acquisition cost (CAC)
- Lifetime value (LTV)
- Churn rate
- Net Promoter Score (NPS)

### E4. Exception Summary
- Open reconciliation items
- Pending KYC reviews
- Open fraud alerts
- System errors (last 24h)

### E5. Time-Boxed Access
- Executives can grant temporary access to auditors
- Auto-expiry with email notification
- Watermarked exports during temp access

---

## Workstream F: Feature Flags & Idempotency

### F1. Feature Flag Management
- List all feature flags
- Toggle flags (maker-checker)
- Flag targeting (percentage, users, regions)
- Flag history/audit

### F2. Idempotency Explorer
- Search by idempotency key
- View request/response
- Reset idempotency (maker-checker)
- Expired key cleanup

### F3. Scheduler Monitor
- Scheduled job list
- Last run status
- Next run time
- Manual trigger (maker-checker)
- Job logs

---

## Data Models (Console Types)

```typescript
// SSE Types
export interface SSEMessage<T> {
  channel: string;
  event: string;
  data: T;
  timestamp: string;
  id: string;
}

export interface SSEConnection {
  id: string;
  channels: string[];
  connected_at: string;
  last_ping_at: string;
  status: "connected" | "disconnected" | "reconnecting";
}

// System Health
export interface SystemHealth {
  timestamp: string;
  overall_status: "healthy" | "degraded" | "unhealthy";
  services: ServiceHealth[];
  metrics: SystemMetrics;
}

export interface ServiceHealth {
  name: string;
  status: "up" | "down" | "degraded";
  version: string;
  instances: number;
  cpu_percent: number;
  memory_percent: number;
  error_rate: number;
  latency_p95: number;
  last_check: string;
}

export interface SystemMetrics {
  transactions_per_second: number;
  api_requests_per_second: number;
  db_query_time_ms: number;
  redis_latency_ms: number;
  kafka_consumer_lag: number;
}

// Queue Metrics
export interface QueueMetrics {
  timestamp: string;
  queues: QueueInfo[];
}

export interface QueueInfo {
  name: string;
  depth: number;
  processing_rate: number; // messages/second
  consumer_count: number;
  status: "normal" | "warning" | "critical";
  oldest_message_age_seconds: number;
}

// Audit Event (SSE)
export interface AuditEvent {
  id: string;
  timestamp: string;
  actor: {
    id: string;
    type: "user" | "system" | "api";
    name?: string;
    email?: string;
  };
  action: {
    type: string;
    description: string;
  };
  target: {
    type: string;
    id: string;
    name?: string;
  };
  context: {
    ip_address: string;
    user_agent: string;
    session_id: string;
    request_id: string;
  };
  result: "success" | "failure" | "pending";
  reason?: string;
}

// Executive KPI
export interface ExecutiveKPI {
  timestamp: string;
  gmv: {
    today: string;
    yesterday: string;
    week_over_week_change: number;
  };
  transactions: {
    today: number;
    yesterday: number;
    per_second: number;
  };
  users: {
    active_now: number;
    new_today: number;
    total: number;
  };
  revenue: {
    today: string;
    target: string;
    progress_percent: number;
  };
  health: {
    uptime_percent: number;
    last_incident?: string;
  };
}

// Feature Flag
export interface FeatureFlag {
  id: string;
  name: string;
  description: string;
  enabled: boolean;
  targeting?: {
    percentage: number;
    user_ids?: string[];
    regions?: string[];
  };
  created_at: string;
  updated_at: string;
  updated_by: string;
}

// Idempotency
export interface IdempotencyEntry {
  key: string;
  request_hash: string;
  response_body: string;
  created_at: string;
  expires_at: string;
  status: "active" | "expired";
}

// Filters
export interface AuditFilter {
  actor_id?: string;
  target_type?: string;
  target_id?: string;
  action_type?: string;
  date_from?: string;
  date_to?: string;
  result?: "success" | "failure";
  search?: string;
  page?: number;
  per_page?: number;
}

export interface QueueFilter {
  name?: string;
  status?: "normal" | "warning" | "critical";
  min_depth?: number;
}

// Actions
export interface ReplayOutboxParams {
  message_ids: string[];
  reason: string;
}

export interface ReplayWebhookParams {
  webhook_id: string;
  reason: string;
}

export interface ToggleFeatureFlagParams {
  flag_id: string;
  enabled: boolean;
  reason: string;
}

export interface ResetIdempotencyParams {
  key: string;
  reason: string;
}
```

---

## SSE Implementation Details

### Frontend Hook Example
```typescript
// hooks/useSSE.ts
export function useSSEChannel<T>(channel: string, onMessage: (data: T) => void) {
  useEffect(() => {
    const sse = new EventSource(`/api/sse?channels=${channel}`);
    
    sse.addEventListener(channel, (event) => {
      const data = JSON.parse(event.data);
      onMessage(data);
    });
    
    sse.onerror = () => {
      // Auto-reconnect handled by browser
      console.warn(`SSE error on channel: ${channel}`);
    };
    
    return () => sse.close();
  }, [channel, onMessage]);
}

// Usage in component
function HealthDashboard() {
  const [health, setHealth] = useState<SystemHealth | null>(null);
  
  useSSEChannel<SystemHealth>('system:health', (data) => {
    setHealth(data);
  });
  
  return <HealthDisplay data={health} />;
}
```

### Backend SSE Handler (promeys-go)
```go
// SSE connection management
- Maintain map of active connections
- Heartbeat goroutine (30s ping)
- Channel subscription management
- Broadcast to relevant connections on events
```

---

## UI Components Needed

### New Components
- `LiveChart` - Chart with SSE data feed
- `HealthIndicator` - Pulsing status indicator
- `QueueDepthBar` - Visual queue depth bar
- `AuditFeed` - Scrolling audit event list
- `KPICard` - Real-time updating KPI card
- `MetricSparkline` - Mini sparkline graph
- `SystemStatusGrid` - Service status grid
- `ExportDialog` - Watermarked export options

---

## Exit Criteria

1. **SSE Framework**
   - [ ] SSE connection stable for >30 minutes
   - [ ] Auto-reconnect on disconnect
   - [ ] Channel subscription works
   - [ ] Message deduplication works

2. **System Health Board**
   - [ ] Live service status visible
   - [ ] Metrics update in real-time
   - [ ] Alert console shows new alerts immediately
   - [ ] Charts animate smoothly

3. **Queue Monitor**
   - [ ] Queue depths update live
   - [ ] Critical alerts when depth exceeds threshold
   - [ ] Can retry failed messages
   - [ ] Kafka lag visible

4. **Audit Console**
   - [ ] Live audit stream works
   - [ ] Search and filters work
   - [ ] Export with watermarks
   - [ ] Full audit detail view

5. **Executive Dashboard**
   - [ ] KPIs update in real-time
   - [ ] Charts show live data
   - [ ] Mobile-responsive layout
   - [ ] Time-boxed access works

6. **General**
   - [ ] All privileged actions use maker-checker
   - [ ] Full audit trail
   - [ ] TypeScript strict mode passes
   - [ ] Performance: <100ms latency from event to display
