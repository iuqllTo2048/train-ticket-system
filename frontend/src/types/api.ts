export interface RouteQuery { from?: string; to?: string }
export type Strategy = 'price' | 'seats'
export interface RecommendationQuery extends RouteQuery { strategy: Strategy; k: number }

export interface Train {
  id: string
  from_station: string
  to_station: string
  price_cents: number
  total_seats: number
  available_seats: number
  created_at: string
  updated_at: string
}
export type CreateTrain = Pick<Train, 'id' | 'from_station' | 'to_station' | 'price_cents' | 'total_seats'>
export type UpdateTrain = Partial<Pick<Train, 'from_station' | 'to_station' | 'price_cents'>>
export interface PurchaseRequest { user_id: string; quantity: number }
export interface TaskReceipt { task_id: number; message: string }

export interface Order {
  id: number
  order_no: string
  train_id: string
  user_id: string
  quantity: number
  unit_price_cents: number
  total_amount_cents: number
  status: string
  created_at: string
  updated_at: string
  seat_numbers?: number[]
}

export type TaskStatus = 'pending' | 'running' | 'completed' | 'failed'
export interface TaskInfo {
  id: number
  name: string
  status: TaskStatus
  created_at: string
  started_at: string
  finished_at: string
  duration: number
  error: string
  result_ref?: string
}

export interface TaskMetadata { id: number; name: string }
export interface RingQueueState {
  physical: (TaskMetadata | null)[]
  logical: TaskMetadata[]
  head: number
  tail: number
  size: number
  capacity: number
}
export interface WorkerState {
  id: number
  status: 'idle' | 'running' | 'stopped'
  task: TaskMetadata | null
}
export interface RuntimeSnapshot {
  queue: { queue: RingQueueState; closed: boolean }
  workers: WorkerState[]
  worker_count: number
  running_count: number
  idle_count: number
  stopped_count: number
  captured_at: string
}

export interface Trace<T> { steps: T[] | null; truncated: boolean }
export interface TrieNode {
  char: string
  path: string
  is_end: boolean
  children: TrieNode[]
}
export interface TrieStep { operation: string; path: string }
export interface TrieRun {
  prefix: string
  limit: number
  tree: TrieNode
  results: string[]
  trace: Trace<TrieStep>
}
export interface HeapStep { operation: string; data: Train[] | null; indices: number[] | null }
export interface HeapRun {
  strategy: Strategy
  k: number
  results: Train[]
  trace: Trace<HeapStep> | null
}
export interface BitmapState {
  size: number
  free: number
  occupied: number
  bits: boolean[]
  words: string[]
}
export interface SeatSnapshot {
  train_id: string
  total_seats: number
  available_seats: number
  bitmap: BitmapState
}
export interface BitmapStep { operation: string; index: number }
export interface SeatPreview {
  train_id: string
  quantity: number
  success: boolean
  seat_numbers: number[]
  before: BitmapState
  after: BitmapState
  trace: Trace<BitmapStep>
  preview: boolean
}
