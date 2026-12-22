// Dashboard: Join Storage
//
// Join storage metrics (labels: service, name) for HashMap, RocksDB and Aerospike.

local g = import 'github.com/grafana/grafonnet/gen/grafonnet-v11.0.0/main.libsonnet';
local lib = import '_lib.libsonnet';

local svcFilter     = 'service=~"$service"';
local storageFilter = '%s, name=~"$storage"' % svcFilter;
local storageMetric(suffix, filter) = '__name__=~"(hashmap|rocksdb|aerospike)_join_storage_%s", %s' % [suffix, filter];

lib.dashboard(
  title='%s / Join Storage' % lib.svc,
  uid='%s-storage' % lib.svc,
  tags=['storage'],
  variables=[
    lib.dsVar,
    lib.serviceVar,
    lib.labelVar('storage', 'name', '', storageMetric('count', svcFilter)),
  ],
  panels=[
    // -------------------------------------------------------------------------
    // Row: Storage Size
    // -------------------------------------------------------------------------
    lib.row('Storage Size'),

    lib.ts(
      title='Element Count',
      targets=[
        lib.promQ(
          '{%s}' % storageMetric('count', storageFilter),
          '{{service}} / {{name}}'
        ),
      ],
      w=12, h=8,
      unit='short',
    ),

    lib.stat(
      title='Current Element Count',
      targets=[
        lib.promQ(
          '{%s}' % storageMetric('count', storageFilter),
          '{{service}} / {{name}}'
        ),
      ],
      w=12, h=4,
      unit='short',
      reduceCalc='lastNotNull',
    ),

    // -------------------------------------------------------------------------
    // Row: Evictions (TTL rotation)
    // -------------------------------------------------------------------------
    lib.row('TTL Evictions'),

    lib.ts(
      title='Eviction Rate',
      targets=[
        lib.rate(
          '',
          storageMetric('evictions_total', storageFilter),
          '{{service}} / {{name}}'
        ),
      ],
      w=12, h=8,
      unit='ops',
    ),

    lib.stat(
      title='Total Evictions',
      targets=[
        lib.promQ(
          'sum({%s}) by (service, name)' % storageMetric('evictions_total', storageFilter),
          '{{service}} / {{name}}'
        ),
      ],
      w=12, h=4,
      unit='short',
      reduceCalc='lastNotNull',
    ),

    // Combined: count vs eviction rate to spot memory pressure
    lib.ts(
      title='Count vs Eviction Rate (combined)',
      targets=[
        lib.promQ(
          '{%s}' % storageMetric('count', storageFilter),
          'count {{service}}/{{name}}'
        ),
        lib.rate(
          '',
          storageMetric('evictions_total', storageFilter),
          'eviction/s {{service}}/{{name}}'
        ),
      ],
      w=24, h=10,
      unit='short',
    ),
    lib.row('Storage Errors'),
    lib.ts(
      title='Storage Error Rate',
      targets=[lib.rate('', storageMetric('errors_total', storageFilter), '{{service}} / {{name}}')],
      w=12, h=8,
      unit='ops',
    ),
    lib.stat(
      title='Total Storage Errors',
      targets=[lib.promQ('sum({%s}) by (service, name)' % storageMetric('errors_total', storageFilter), '{{service}} / {{name}}')],
      w=12, h=4,
      unit='short',
      reduceCalc='lastNotNull',
    ),
  ]
)
