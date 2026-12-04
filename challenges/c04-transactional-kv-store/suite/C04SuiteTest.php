<?php

declare(strict_types=1);

namespace Exercises\C04;

require_once __DIR__ . '/C04.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for C4 — Transactional key-value store (challenges/c04-transactional-kv-store). */
final class C04SuiteTest extends TestCase
{
    private const float TIME_LIMIT = 0.5;

    public function testSettingTheSameValueDoesNotDoubleCount(): void
    {
        $db = new KVStore();
        $db->set('a', '1');
        $db->set('a', '1');
        self::assertSame(1, $db->count('1'));
    }

    public function testCountOfUnknownValueAndAfterDelete(): void
    {
        $db = new KVStore();
        self::assertSame(0, $db->count('never'));
        $db->set('a', 'x');
        $db->delete('a');
        $db->delete('a');
        self::assertSame(0, $db->count('x'));
    }

    public function testEmptyStringIsAValue(): void
    {
        $db = new KVStore();
        $db->set('a', '');
        self::assertSame('', $db->get('a'));
        self::assertSame(1, $db->count(''));
        self::assertTrue($db->delete('a'));
    }

    public function testNumericStringsStayStrings(): void
    {
        // PHP turns the array key "1" into the int 1: get() must still return a string.
        $db = new KVStore();
        $db->set('1', '2');
        $db->set('01', '2');
        self::assertSame('2', $db->get('1'));
        self::assertSame('2', $db->get('01'));
        self::assertSame(2, $db->count('2'));
        self::assertSame(0, $db->count('02'));
    }

    public function testInstancesAreIndependent(): void
    {
        $first = new KVStore();
        $second = new KVStore();
        $first->set('a', '1');
        $first->begin();
        self::assertNull($second->get('a'));
        $this->expectException(NoTransaction::class);
        $second->rollback();
    }

    public function testRollbackAfterManyChangesToOneKey(): void
    {
        $db = new KVStore();
        $db->set('a', '1');
        $db->begin();
        foreach (['2', '3', '4'] as $value) {
            $db->set('a', $value);
        }
        $db->delete('a');
        $db->set('a', '5');
        $db->rollback();
        self::assertSame('1', $db->get('a'));
        self::assertSame([1, 0, 0, 0, 0], array_map($db->count(...), ['1', '2', '3', '4', '5']));
    }

    public function testInnerDeleteOfOuterCreation(): void
    {
        $db = new KVStore();
        $db->begin();
        $db->set('new', 'v');
        $db->begin();
        self::assertTrue($db->delete('new'));
        self::assertSame(0, $db->count('v'));
        $db->rollback();
        self::assertSame('v', $db->get('new'));
        self::assertSame(1, $db->count('v'));
        $db->rollback();
        self::assertNull($db->get('new'));
        self::assertSame(0, $db->count('v'));
    }

    public function testDeleteOfMissingKeyInsideATransaction(): void
    {
        $db = new KVStore();
        $db->begin();
        self::assertFalse($db->delete('ghost'));
        $db->rollback();
        self::assertNull($db->get('ghost'));
        self::assertSame(0, $db->count('ghost'));
    }

    public function testEmptyTransactionRollbackIsANoOp(): void
    {
        $db = new KVStore();
        $db->set('a', '1');
        $db->begin();
        $db->rollback();
        self::assertSame('1', $db->get('a'));
        self::assertSame(1, $db->count('1'));
    }

    public function testInnerRollbackThenOuterCommit(): void
    {
        $db = new KVStore();
        $db->begin();
        $db->set('outer', '1');
        $db->begin();
        $db->set('inner', '2');
        $db->rollback();
        $db->commit();
        self::assertSame('1', $db->get('outer'));
        self::assertNull($db->get('inner'));
    }

    public function testRollbackAfterCommitOnlyUndoesTheNewTransaction(): void
    {
        $db = new KVStore();
        $db->begin();
        $db->set('a', '1');
        $db->commit();
        $db->begin();
        $db->set('a', '2');
        $db->set('b', '3');
        $db->rollback();
        self::assertSame('1', $db->get('a'));
        self::assertNull($db->get('b'));
        self::assertSame(1, $db->count('1'));
        self::assertSame(0, $db->count('2'));
    }

    public function testRandomOperationsMatchModel(): void
    {
        $rng = new Randomizer(new Mt19937(4));
        $ops = ['set', 'set', 'get', 'delete', 'count', 'begin', 'rollback', 'commit'];
        for ($round = 0; $round < 50; $round++) {
            // The model is a plain array with a full copy per transaction: slow but obviously right.
            $db = new KVStore();
            $data = [];
            $saved = [];
            for ($step = 0; $step < 300; $step++) {
                $op = $ops[$rng->getInt(0, count($ops) - 1)];
                $key = 'abcd'[$rng->getInt(0, 3)];
                $value = 'xyz'[$rng->getInt(0, 2)];
                switch ($op) {
                    case 'set':
                        $db->set($key, $value);
                        $data[$key] = $value;
                        break;
                    case 'get':
                        self::assertSame($data[$key] ?? null, $db->get($key), "step $step");
                        break;
                    case 'delete':
                        self::assertSame(isset($data[$key]), $db->delete($key), "step $step");
                        unset($data[$key]);
                        break;
                    case 'count':
                        break; // checked after every step
                    case 'begin':
                        $db->begin();
                        $saved[] = $data;
                        break;
                    default: // rollback or commit
                        $threw = false;
                        try {
                            $db->$op();
                        } catch (NoTransaction) {
                            $threw = true;
                        }
                        self::assertSame($saved === [], $threw, "step $step");
                        if ($op === 'rollback' && $saved !== []) {
                            $data = array_pop($saved);
                        } elseif ($op === 'commit') {
                            $saved = [];
                        }
                }
                foreach (['x', 'y', 'z'] as $v) {
                    self::assertSame(count(array_keys($data, $v, true)), $db->count($v), "step $step");
                }
            }
        }
    }

    public function testRunUsesAFreshStoreEachTime(): void
    {
        self::assertSame([], C04::run("SET a 1\nBEGIN"));
        self::assertSame(['NULL', 'NO TRANSACTION'], C04::run("GET a\nROLLBACK"));
    }

    /** @return iterable<array{string, list<string>}> */
    public static function runCases(): iterable
    {
        yield ['', []];
        yield ["\n   \n\t\n", []];
        // Command names ignore case; keys and values don't.
        yield ["set a Hello\nGet a\nGET A", ['Hello', 'NULL']];
        yield ["SET k V\ncount V\ncount v", ['1', '0']];
        // Unknown commands keep the name as typed.
        yield ['fly away', ['ERROR unknown command fly']];
        yield ['Fly', ['ERROR unknown command Fly']];
        // Argument errors use the upper-case name.
        yield ['set a', ['ERROR wrong number of arguments for SET']];
        yield ['SET a b c', ['ERROR wrong number of arguments for SET']];
        yield ['begin now', ['ERROR wrong number of arguments for BEGIN']];
        yield ['COUNT', ['ERROR wrong number of arguments for COUNT']];
        yield ['delete a b', ['ERROR wrong number of arguments for DELETE']];
        yield ['ROLLBACK 1', ['ERROR wrong number of arguments for ROLLBACK']];
        // Commands without output.
        yield ["DELETE missing\nBEGIN\nSET a 1\nCOMMIT", []];
        yield ["COMMIT\ncommit", ['NO TRANSACTION', 'NO TRANSACTION']];
        // Indentation and extra spaces between words.
        yield ["   SET   a    1  \n\tGET a", ['1']];
        // An error line doesn't stop the script.
        yield ["GET\nSET a 1\nGET a", ['ERROR wrong number of arguments for GET', '1']];
        // PHP only: numeric keys and values come back as strings, and Windows line ends work.
        yield ["SET 1 2\r\nGET 1\r\nCOUNT 2", ['2', '1']];
    }

    /** @param list<string> $output */
    #[DataProvider('runCases')]
    public function testRunEdgeCases(string $script, array $output): void
    {
        self::assertSame($output, C04::run($script));
    }

    public function testCommitCostDoesNotDependOnStoreSize(): void
    {
        $db = new KVStore();
        for ($i = 0; $i < 200_000; $i++) {
            $db->set("k$i", 'v');
        }
        $started = hrtime(true);
        for ($i = 0; $i < 500; $i++) {
            $db->begin();
            $db->set('k1', (string) $i);
            $db->commit();
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - commit() should not copy the whole store', $elapsed),
        );
        self::assertSame('499', $db->get('k1'));
    }

    public function testCountStaysFastInsideDeepTransactions(): void
    {
        $db = new KVStore();
        for ($i = 0; $i < 10_000; $i++) {
            $db->begin();
            $db->set("k$i", (string) ($i % 10));
        }
        $started = hrtime(true);
        for ($i = 0; $i < 1_000; $i++) {
            self::assertSame(1_000, $db->count('3'));
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - count() should not walk the transactions', $elapsed),
        );
        for ($i = 0; $i < 10_000; $i++) {
            $db->rollback();
        }
        self::assertSame(0, $db->count('3'));
    }
}
