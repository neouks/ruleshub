export interface BaseResponse<T = unknown> {
    code: number;
    msg: string;
    data: T;
}

export interface LoginRequest {
    username: string;
    password: string;
}

export interface LoginResponse {
    token: string;
}

export interface DashboardStats {
    poc_count: number;
    fingerprint_count: number;
    dictionary_count: number;
    poc_tag_stats?: PocTagStat[];
    poc_severity_stats?: PocSeverityStat[];
    poc_source_stats?: PocSourceStat[];
    sources?: string[];
    new_pocs_last_7_days?: number;
    new_fingerprints_last_7_days?: number;
}

export interface PocTagStat {
    tag: string;
    count: number;
}

export interface PocSeverityStat {
    severity: string;
    count: number;
}

export interface PocSourceStat {
    source: string;
    count: number;
}

export interface FingerprintScanOptions {
    active_probe?: boolean;
    shiro_active_probe?: boolean;
    probe_404?: boolean;
}

export interface DirectoryScanOptions {
    status_codes?: number[];
    filter_invalid_page?: boolean;
    recursion_depth?: number;
    liveness_detection?: boolean;
}

export interface PocScanOptions {
    category?: string;
    id_keyword?: string;
    name_keyword?: string;
    poc_ids?: string[];
    threads?: number;
}

export interface TaskScanOptions {
    fingerprint?: FingerprintScanOptions;
    directory?: DirectoryScanOptions;
    poc?: PocScanOptions;
}

export type ScanModuleType = 'fingerprint' | 'directory' | 'poc';

export type ScanToolType = 'fingerprint' | 'directory' | 'poc' | 'command';
export type ScanToolStatus = 'enabled' | 'disabled' | 'unloaded';
export type ScanTaskStatus = 'pending' | 'running' | 'completed' | 'failed' | 'stopped';
export type ScanStepStatus = 'pending' | 'running' | 'completed' | 'failed' | 'skipped';
export type ScanResultKind = 'asset' | 'fingerprint' | 'poc' | 'directory' | 'raw';

export interface ScanToolOptionDefinition {
    key: string;
    label: string;
    type: string;
    default?: unknown;
    required?: boolean;
    dictionary?: boolean;
    description?: string;
}

export interface ScanTool {
    id: string;
    name: string;
    display_name: string;
    type: ScanToolType;
    status: ScanToolStatus;
    command?: string;
    args?: string[];
    version?: string;
    description?: string;
    options?: ScanToolOptionDefinition[];
    created_at?: string;
    updated_at?: string;
}

export interface ScanFinding {
    kind: ScanResultKind;
    target: string;
    title: string;
    severity?: string;
    source?: string;
    evidence?: string;
    metadata?: Record<string, unknown>;
    created_at: string;
}

export interface ScanWorkflowStep {
    id: string;
    name: string;
    tool_name: string;
    tool_type: ScanToolType;
    enabled: boolean;
    input_from?: string[];
    options?: Record<string, unknown>;
    status: ScanStepStatus;
    input?: string[];
    output?: ScanFinding[];
    error?: string;
    started_at?: string;
    ended_at?: string;
}

export interface ScanWorkflow {
    mode: string;
    steps: ScanWorkflowStep[];
}

export interface ScanResultSummary {
    targets: number;
    assets: number;
    fingerprints: number;
    directories: number;
    poc_matches: number;
    raw_findings: number;
    failed_steps: number;
    finished_steps: number;
    total_steps: number;
}

export interface ScanTask {
    id: string;
    name: string;
    targets: string[];
    status: ScanTaskStatus;
    workflow: ScanWorkflow;
    summary: ScanResultSummary;
    error?: string;
    started_at?: string;
    ended_at?: string;
    created_at: string;
    updated_at: string;
}

export interface ScanWorkflowStepRequest {
    id?: string;
    tool_name: string;
    enabled?: boolean;
    input_from?: string[];
    options?: Record<string, unknown>;
}

export interface ScanTaskCreateRequest {
    name: string;
    targets: string[];
    workflow: {
        mode: string;
        steps: ScanWorkflowStepRequest[];
    };
}

export interface ScanTaskCreateResponse {
    task_id: string;
    status: ScanTaskStatus;
    task: ScanTask;
}

export interface POCInfo {
    name: string;
    author?: string;
    severity?: string;
    description?: string;
    tags?: string[];
    reference?: string[];
}

export interface POC {
    id: string;
    template_id: string;
    info: POCInfo;
    raw_content?: string;
    source?: string;
    file_path?: string;
    created_at: string;
    updated_at: string;
}

export interface PocScanResult {
    http_request?: string;
    http_response?: string;
    matchers?: string[];
    matched: boolean;
    matched_at?: string;
    matcher_status?: boolean;
    timestamp?: string;
    duration?: string;
    console_output?: string;
    raw_json?: Record<string, unknown>[];
}

export interface PocTestResponse {
    results?: Record<string, Record<string, PocScanResult>>;
    summary?: Record<string, number>;
}

export interface PocShareCreateRequest {
    expire_hours?: number;
    frontend_base_url?: string;
}

export interface PocShareCreateResponse {
    poc_id: string;
    share_token: string;
    share_url: string;
    share_api_url: string;
    expires_at: string;
    expire_hours: number;
}

export interface PocShareGetResponse {
    item: POC;
    expires_at: string;
}

export interface Fingerprint {
    id: string;
    name: string;
    tags?: string[];
    path?: string[];
    dsl: string[];
    condition?: string;
    created_at: string;
    updated_at: string;
}

export interface Dictionary {
    id: string;
    name: string;
    category?: string;
    type?: string;
    description?: string;
    content?: string[];
    content_text?: string;
    count?: number;
    created_at?: string;
    updated_at: string;
}

export interface PageResult<T> {
    items: T[];
    page: number;
    page_size: number;
    total: number;
}
