<?php

declare(strict_types=1);

namespace Exercises\C04;

require_once __DIR__ . '/C04.php';

use PHPUnit\Framework\TestCase;

/** Tests for C4 — Transactional key-value store (challenges/c04-transactional-kv-store). */
final class C04Test extends TestCase
{
    private const float TIME_LIMIT = 0.5;

    public function testBasicOps(): void
    {
        $db = new KVStore();
        self::assertNull($db->get('a'));
        $db->set('a', '10');
        $db->set('b', '10');
        self::assertSame('10', $db->get('a'));
        self::assertSame(2, $db->count('10'));
        self::assertTrue($db->delete('a'));
        self::assertFalse($db->delete('a'));
        self::assertSame(1, $db->count('10'));
        $db->set('b', '20');
        self::assertSame(0, $db->count('10'));
        self::assertSame(1, $db->count('20'));
    }

    public function testRollbackRestoresSetsAndDeletes(): void
    {
        $db = new KVStore();
        $db->set('a', '1');
        $db->begin();
        $db->set('a', '2');
        $db->set('new', 'x');
        $db->delete('a');
        $db->rollback();
        self::assertSame('1', $db->get('a'));
        self::assertNull($db->get('new'));
        self::assertSame(1, $db->count('1'));
        self::assertSame(0, $db->count('x'));
    }

    public function testNestedTransactions(): void
    {
        $db = new KVStore();
        $db->set('a', '1');
        $db->begin();
        $db->set('a', '2');
        $db->begin();
        $db->set('a', '3');
        $db->rollback(); // undoes only the inner transaction
        self::assertSame('2', $db->get('a'));
        $db->rollback();
        self::assertSame('1', $db->get('a'));
    }

    public function testCommitAppliesAllOpenTransactions(): void
    {
        $db = new KVStore();
        $db->begin();
        $db->set('a', '1');
        $db->begin();
        $db->set('b', '2');
        $db->commit();
        self::assertSame('1', $db->get('a'));
        self::assertSame('2', $db->get('b'));
        foreach (['rollback', 'commit'] as $method) { // nothing left open
            try {
                $db->$method();
                self::fail("$method() did not throw NoTransaction");
            } catch (NoTransaction) {
            }
        }
    }

    public function testScriptRunner(): void
    {
        $script = <<<'SCRIPT'

            SET a 10
            GET a
            GET b
            COUNT 10
            BEGIN
            set a 20
            GET a
            COUNT 10
            ROLLBACK
            GET a
            ROLLBACK
            FLY away
            GET

            SCRIPT;
        self::assertSame([
            '10',
            'NULL',
            '1',
            '20',
            '0',
            '10',
            'NO TRANSACTION',
            'ERROR unknown command FLY',
            'ERROR wrong number of arguments for GET',
        ], C04::run($script));
    }

    public function testCountIsFast(): void
    {
        $db = new KVStore();
        for ($i = 0; $i < 100_000; $i++) {
            $db->set("k$i", (string) ($i % 10));
        }
        $started = hrtime(true);
        for ($i = 0; $i < 1_000; $i++) {
            self::assertSame(10_000, $db->count('3'));
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - count() should not scan every key', $elapsed),
        );
    }

    public function testRollbackCostScalesWithChangesNotStoreSize(): void
    {
        $db = new KVStore();
        for ($i = 0; $i < 200_000; $i++) {
            $db->set("k$i", 'v');
        }
        $started = hrtime(true);
        for ($i = 0; $i < 500; $i++) {
            $db->begin();
            $db->set('k1', 'changed');
            $db->rollback();
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - begin()/rollback() should not copy the whole store', $elapsed),
        );
        self::assertSame('v', $db->get('k1'));
    }
}
