import type { PocScanResult, PocTestResponse } from '@/types/api';

export const getSinglePocTestResult = (
  response: PocTestResponse | undefined,
  target: string,
  templateId: string,
) => {
  if (!response?.results) return undefined;
  const targetResults = response.results[target] || Object.values(response.results)[0];
  if (!targetResults) return undefined;
  return targetResults[templateId] || Object.values(targetResults)[0];
};

export const formatPocTestRawJSON = (result?: PocScanResult) => {
  if (!result?.raw_json?.length) return '';
  return result.raw_json.map((item) => JSON.stringify(item, null, 2)).join('\n\n');
};

export const formatPocTestSummary = (result?: PocScanResult) => {
  if (!result) return '无返回结果';
  if (result.matcher_status === undefined || result.matcher_status === null) {
    return '漏洞不存在：nuclei 返回结果中未发现 matcher-status。';
  }
  return result.matcher_status ? '漏洞存在：matcher-status 为 true。' : '漏洞不存在：matcher-status 为 false。';
};
