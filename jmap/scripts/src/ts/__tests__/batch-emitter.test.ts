// Pins batch.ts: every manifest method needs a typed method on JmapBatch, since
// webmail-ui builds batched requests only through these.
import * as ts from 'typescript';
import { MethodCatalog } from '../../schema/method-catalog';
import { SchemaNaming } from '../../schema/schema-naming';
import { sampleManifest } from '../../testing/sample-manifest';
import { BatchEmitter } from '../batch-emitter';
import { TsNaming } from '../ts-naming';
import { TsTemplates } from '../templates';

describe('BatchEmitter', () => {
  const source = new BatchEmitter(new TsTemplates(), new TsNaming()).emit(new MethodCatalog(sampleManifest, new SchemaNaming()));

  it('adds a typed JmapBatch method for each manifest method', () => {
    expect(source).toContain(
      "  EmailQuery(args: Methods['Email/query']['args']): CallHandle<'Email/query'> {\n    return this.call('Email/query', args);\n  }\n",
    );
    expect(source).toContain("  ThreadGet(args: Methods['Thread/get']['args']): CallHandle<'Thread/get'> {");
  });

  it('places the generated methods directly before the ref method', () => {
    expect(source).toMatch(/ThreadGet[^]*?\n {2}\}\n {2}ref<K extends/);
  });
});

interface BatchResultReader {
  get(handle: { name: string; callId: string }): unknown;
}

type BatchResultClass = new (response: { methodResponses: unknown[] }) => BatchResultReader;

interface BatchModuleExports {
  JmapBatchResult?: BatchResultClass;
}

// Transpiles the emitted batch.ts and returns its JmapBatchResult class. The validator
// and error hooks are stubbed: these cases exercise row lookup only.
function loadBatchResultClass(emitted: string): BatchResultClass {
  const { outputText } = ts.transpileModule(emitted, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  });
  const requireStub = (specifier: string): unknown => {
    if (specifier === './validators') {
      return { responseValidators: {} };
    }
    return { onMethodError: () => undefined, onValidationFailure: () => undefined };
  };
  const moduleExports: BatchModuleExports = {};
  new Function('exports', 'require', outputText)(moduleExports, requireStub);
  if (!moduleExports.JmapBatchResult) {
    throw new Error('batch.ts does not export JmapBatchResult');
  }
  return moduleExports.JmapBatchResult;
}

describe('JmapBatchResult row lookup', () => {
  const emitted = new BatchEmitter(new TsTemplates(), new TsNaming()).emit(new MethodCatalog(sampleManifest, new SchemaNaming()));
  const BatchResult = loadBatchResultClass(emitted);

  it('returns the submission response when the implicit Email/set answers the same call id', () => {
    const batchResult = new BatchResult({
      methodResponses: [
        ['EmailSubmission/set', { created: { s1: { id: 's1' } } }, 'c1'],
        ['Email/set', { updated: { e1: null } }, 'c1'],
      ],
    });

    expect(batchResult.get({ name: 'EmailSubmission/set', callId: 'c1' })).toEqual({
      ok: true,
      value: { created: { s1: { id: 's1' } } },
    });
    expect(batchResult.get({ name: 'Email/set', callId: 'c1' })).toEqual({
      ok: true,
      value: { updated: { e1: null } },
    });
  });

  it('answers missingMethodResponse when no row for the call id has the handle method name', () => {
    const batchResult = new BatchResult({ methodResponses: [['Email/set', { updated: {} }, 'c1']] });

    expect(batchResult.get({ name: 'EmailSubmission/set', callId: 'c1' })).toEqual({
      ok: false,
      error: { type: 'missingMethodResponse', description: 'Missing response for callId c1' },
    });
  });
});
