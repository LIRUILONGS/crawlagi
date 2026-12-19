// Ports translations from a reference product bundle while the locale key set catches up with the
// source language. A key whose English source changed is stale even when the reference has the
// same key, so it goes to the hand-translation list unless another reference key with an identical
// English value pins the translation. Run from frontend/:
//   node scripts/fill-locales.mjs report --reference <locales-dir> --out <report.json>
//   node scripts/fill-locales.mjs apply --reference <locales-dir> --translations <map.json>
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const LOCALES_DIR = fileURLToPath(new URL('../src/locales/', import.meta.url));
const SOURCE = 'en';
const TARGETS = ['zh-CN', 'ja', 'ko', 'es'];

function apply() {
    const { options } = parseArgs(process.argv.slice(2));
    const en = readBundle(join(LOCALES_DIR, SOURCE));
    const referenceDir = resolve(options.reference);
    const referenceEn = readBundle(join(referenceDir, SOURCE));
    const translations = JSON.parse(readFileSync(options.translations, 'utf8'));
    const fileByKey = new Map();

    for (const [file, entries] of Object.entries(en)) {
        for (const key of Object.keys(entries)) {
            if (fileByKey.has(key)) {
                throw new Error(`${key} appears in both ${fileByKey.get(key)} and ${file}`);
            }

            fileByKey.set(key, file);
        }
    }

    for (const target of TARGETS) {
        const current = readBundle(join(LOCALES_DIR, target));
        const referenceTarget = readBundle(join(referenceDir, target));
        const plan = buildPlan(en, referenceEn, referenceTarget, current);
        const hand = translations[target] ?? {};
        const needed = new Set();
        const allowed = new Set();

        for (const entries of Object.values(plan.translate)) {
            for (const key of Object.keys(entries)) {
                needed.add(key);
                allowed.add(key);
            }
        }

        for (const entries of Object.values(plan.reuse)) {
            for (const key of Object.keys(entries)) {
                allowed.add(key);
            }
        }

        for (const key of Object.keys(hand)) {
            if (!allowed.has(key)) {
                throw new Error(`${target}: ${key} is not waiting for a hand translation`);
            }

            if (!fileByKey.has(key)) {
                throw new Error(`${target}: ${key} does not exist in ${SOURCE}`);
            }
        }

        for (const key of needed) {
            if (!has(hand, key)) {
                throw new Error(`${target}: ${key} still needs a hand translation`);
            }
        }

        const counts = { reused: 0, translated: 0 };

        for (const [file, sourceEntries] of Object.entries(en)) {
            const reuse = plan.reuse[file] ?? {};
            const oldTarget = current[file] ?? {};
            const next = {};

            for (const [key, value] of Object.entries(sourceEntries)) {
                let translated;

                if (has(hand, key)) {
                    translated = hand[key];
                    counts.translated += 1;
                } else if (has(reuse, key)) {
                    translated = reuse[key];
                    counts.reused += 1;
                } else if (has(plan.translate[file], key)) {
                    throw new Error(`${target}: ${key} has no translation`);
                } else {
                    translated = oldTarget[key];
                }

                if (!sameItems(placeholders(value), placeholders(translated))) {
                    throw new Error(
                        `${target}: ${key} placeholders differ: ${value} -> ${translated}`,
                    );
                }

                if (!sameItems(tags(value), tags(translated))) {
                    throw new Error(`${target}: ${key} tags differ: ${value} -> ${translated}`);
                }

                next[key] = translated;
            }

            writeFileSync(join(LOCALES_DIR, target, file), `${JSON.stringify(next, null, 4)}\n`);
        }

        for (const extra of plan.extra) {
            if (extra.key === '*') {
                throw new Error(`${target}: extra namespace file ${extra.file} must be removed by hand`);
            }
        }

        console.log(`${target}: reused ${counts.reused}, translated ${counts.translated}`);
    }
}

function buildPlan(en, referenceEn, referenceTarget, target) {
    const plan = { extra: [], reuse: {}, targetFiles: Object.keys(target), translate: {} };
    const sourceFiles = Object.keys(en);
    const byValue = buildValueIndex(referenceEn, referenceTarget);

    for (const file of sourceFiles) {
        plan.reuse[file] = {};
        plan.translate[file] = {};

        const sourceKeys = en[file];
        const oldSourceKeys = referenceEn[file] ?? {};
        const oldTargetKeys = referenceTarget[file] ?? {};
        const targetKeys = target[file] ?? {};

        for (const [key, value] of Object.entries(sourceKeys)) {
            const present = has(targetKeys, key);
            const changed = has(oldSourceKeys, key) && oldSourceKeys[key] !== value;

            if (present && !changed) {
                continue;
            }

            const reused = reusableTranslation(byValue, key, value, oldSourceKeys, oldTargetKeys);

            if (reused !== null) {
                plan.reuse[file][key] = reused;
            } else {
                plan.translate[file][key] = {
                    en: value,
                    previous: present ? targetKeys[key] : null,
                    reason: present ? 'source-changed' : 'missing',
                };
            }
        }

        for (const key of Object.keys(targetKeys)) {
            if (!has(sourceKeys, key)) {
                plan.extra.push({ file, key });
            }
        }
    }

    for (const file of plan.targetFiles) {
        if (!sourceFiles.includes(file)) {
            plan.extra.push({ file, key: '*' });
        }
    }

    return plan;
}

function buildValueIndex(referenceEn, referenceTarget) {
    const index = new Map();

    for (const [file, entries] of Object.entries(referenceEn)) {
        for (const [key, value] of Object.entries(entries)) {
            const translation = referenceTarget[file]?.[key];

            if (typeof translation === 'string') {
                const candidates = index.get(value) ?? [];
                candidates.push({ file, key, translation });
                index.set(value, candidates);
            }
        }
    }

    return index;
}

function countKeys(map) {
    return Object.values(map).reduce((total, entries) => total + Object.keys(entries).length, 0);
}

function has(object, key) {
    return Object.prototype.hasOwnProperty.call(object, key);
}

function localeFiles(dir) {
    return readdirSync(dir)
        .filter((file) => file.endsWith('.json'))
        .sort();
}

function parseArgs(argv) {
    const [mode = 'report', ...rest] = argv;
    const options = {};

    for (let index = 0; index < rest.length; index += 2) {
        options[rest[index].replace(/^--/, '')] = rest[index + 1];
    }

    if (!options.reference) {
        throw new Error('--reference <locales-dir> is required');
    }

    return { mode, options };
}

function placeholders(value) {
    return [...value.matchAll(/{{[^}]+}}/g)].map((match) => match[0]).sort();
}

function readBundle(dir) {
    const bundle = {};

    for (const file of localeFiles(dir)) {
        const entries = JSON.parse(readFileSync(join(dir, file), 'utf8'));

        for (const [key, value] of Object.entries(entries)) {
            if (typeof value !== 'string') {
                throw new Error(`${dir}/${file}: ${key} is not a string`);
            }
        }

        bundle[file] = entries;
    }

    return bundle;
}

function report() {
    const { options } = parseArgs(process.argv.slice(2));
    const en = readBundle(join(LOCALES_DIR, SOURCE));
    const referenceDir = resolve(options.reference);
    const referenceEn = readBundle(join(referenceDir, SOURCE));
    const report = { locales: {}, source: SOURCE, sourceKeys: countKeys(en) };

    for (const target of TARGETS) {
        const current = readBundle(join(LOCALES_DIR, target));
        const referenceTarget = readBundle(join(referenceDir, target));
        const plan = buildPlan(en, referenceEn, referenceTarget, current);
        const translate = Object.fromEntries(
            Object.entries(plan.translate)
                .map(([file, entries]) => [
                    file,
                    Object.entries(entries).map(([key, entry]) => ({ key, ...entry })),
                ])
                .filter(([, entries]) => entries.length > 0),
        );
        report.locales[target] = {
            changed: translateFlat(plan.translate, 'source-changed'),
            extra: plan.extra.length,
            extraKeys: plan.extra,
            missing: translateFlat(plan.translate, 'missing'),
            reuse: plan.reuse,
            reused: countKeys(plan.reuse),
            toTranslate: countKeys(plan.translate),
            translate,
        };

        console.log(
            `${target}: ${report.locales[target].missing} missing, ${report.locales[target].changed} changed, ` +
                `${report.locales[target].extra} extra; reuse ${report.locales[target].reused}, ` +
                `translate ${report.locales[target].toTranslate}`,
        );
    }

    if (options.out) {
        writeFileSync(options.out, `${JSON.stringify(report, null, 4)}\n`);
        console.log(`report written to ${options.out}`);
    }
}

function reusableTranslation(byValue, key, value, oldSourceKeys, oldTargetKeys) {
    if (has(oldSourceKeys, key) && oldSourceKeys[key] === value && has(oldTargetKeys, key)) {
        return oldTargetKeys[key];
    }

    const translations = [...new Set((byValue.get(value) ?? []).map((candidate) => candidate.translation))];

    return translations.length === 1 ? translations[0] : null;
}

function sameItems(left, right) {
    return left.length === right.length && left.every((item, index) => item === right[index]);
}

function tags(value) {
    return [...value.matchAll(/<\/?[^>]+>/g)].map((match) => match[0]).sort();
}

function translateFlat(translate, reason) {
    return Object.values(translate)
        .flatMap((entries) => Object.entries(entries))
        .filter(([, entry]) => entry.reason === reason).length;
}

const { mode } = parseArgs(process.argv.slice(2));

if (mode === 'report') {
    report();
} else if (mode === 'apply') {
    if (!existsSync(process.argv[process.argv.indexOf('--translations') + 1])) {
        throw new Error('--translations <map.json> is required');
    }

    apply();
} else {
    throw new Error(`Unknown mode: ${mode}`);
}
