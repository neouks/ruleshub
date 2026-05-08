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

export interface TaskRequest {
    type: 'poc' | 'fingerprint';
    rule_id: string;
    target: string;
    scan_module?: ScanModuleType;
    options?: TaskScanOptions;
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

export type TaskCreateRequest = TaskRequest;

export interface TaskResponse {
    task_id: string;
    status: string;
}

export interface TaskDetail {
    id: string;
    type: string;
    target: string;
    rule_id: string;
    status: string;
    result: string;
    error: string;
    scan_module?: ScanModuleType | string;
    options?: TaskScanOptions | Record<string, unknown>;
    created_at: string;
    updated_at: string;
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
