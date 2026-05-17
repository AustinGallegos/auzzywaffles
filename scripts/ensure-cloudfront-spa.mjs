import { execFileSync } from 'node:child_process';
import { writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';

const SPA_ERROR_CODES = [403, 404];

function runAws(args) {
  return execFileSync('aws', args, {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'inherit'],
  });
}

export function withSpaFallback(distributionConfig) {
  const currentItems = distributionConfig.CustomErrorResponses?.Items ?? [];
  const preservedItems = currentItems.filter(
    (item) => !SPA_ERROR_CODES.includes(Number(item.ErrorCode)),
  );

  const spaFallbackItems = SPA_ERROR_CODES.map((errorCode) => ({
    ErrorCode: errorCode,
    ResponsePagePath: '/index.html',
    ResponseCode: '200',
    ErrorCachingMinTTL: 0,
  }));

  const nextItems = [...preservedItems, ...spaFallbackItems].sort(
    (a, b) => Number(a.ErrorCode) - Number(b.ErrorCode),
  );

  return {
    ...distributionConfig,
    CustomErrorResponses: {
      Quantity: nextItems.length,
      ...(nextItems.length > 0 ? { Items: nextItems } : {}),
    },
  };
}

function main() {
  const distributionId = process.argv[2];

  if (!distributionId) {
    console.error('Usage: node scripts/ensure-cloudfront-spa.mjs <distribution-id>');
    process.exit(1);
  }

  const rawConfig = runAws([
    'cloudfront',
    'get-distribution-config',
    '--id',
    distributionId,
    '--output',
    'json',
  ]);

  const { ETag, DistributionConfig } = JSON.parse(rawConfig);
  const updatedDistributionConfig = withSpaFallback(DistributionConfig);

  if (JSON.stringify(updatedDistributionConfig) === JSON.stringify(DistributionConfig)) {
    console.log(`CloudFront distribution ${distributionId} already has SPA fallback configured.`);
    return;
  }

  const outputPath = path.join(tmpdir(), `cloudfront-spa-config-${distributionId}.json`);
  writeFileSync(outputPath, `${JSON.stringify(updatedDistributionConfig, null, 2)}\n`);

  runAws([
    'cloudfront',
    'update-distribution',
    '--id',
    distributionId,
    '--if-match',
    ETag,
    '--distribution-config',
    `file://${outputPath}`,
  ]);

  console.log(`Updated CloudFront distribution ${distributionId} with SPA fallback for 403/404.`);
}

if (import.meta.url === `file://${process.argv[1]}`) {
  main();
}
