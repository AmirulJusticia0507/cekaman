const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const { normalizeEntity } = require('../.test-build/index.js');

const fixturePath = path.resolve(process.cwd(), '../shared/normalizer/fixtures.json');
const fixtures = JSON.parse(fs.readFileSync(fixturePath, 'utf8'));

test('matches shared normalization fixtures', () => {
  for (const fixture of fixtures) {
    assert.deepEqual(normalizeEntity(fixture.input, fixture.provider), fixture.expected, `${fixture.input} / ${fixture.provider ?? ''}`);
  }
});

test('normalization is idempotent', () => {
  const once = normalizeEntity('0812 3456 7890');
  assert.deepEqual(normalizeEntity(once.normalizedValue), once);
});
