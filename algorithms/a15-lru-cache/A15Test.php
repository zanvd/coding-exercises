<?php

declare(strict_types=1);

namespace Exercises\A15;

require_once __DIR__ . '/A15.php';

use PHPUnit\Framework\TestCase;

/** Tests for A15 — LRU cache (algorithms/a15-lru-cache). */
final class A15Test extends TestCase
{
    private const float TIME_LIMIT = 1.0;

    public function testEvictionAndUseOrder(): void
    {
        $c = new LRUCache(2);
        $c->put(1, 1);
        $c->put(2, 2);
        self::assertSame(1, $c->get(1)); // 1 is now most recently used
        $c->put(3, 3); // evicts 2
        self::assertSame(-1, $c->get(2));
        $c->put(4, 4); // evicts 1
        self::assertSame(-1, $c->get(1));
        self::assertSame(3, $c->get(3));
        self::assertSame(4, $c->get(4));
        $c->put(3, 30); // an update counts as a use
        $c->put(5, 5); // evicts 4
        self::assertSame(-1, $c->get(4));
        self::assertSame(30, $c->get(3));
        self::assertSame(5, $c->get(5));
        self::assertCount(2, $c);
    }

    public function testCapacityOne(): void
    {
        $one = new LRUCache(1);
        $one->put('a', 1);
        $one->put('b', 2);
        self::assertSame(-1, $one->get('a'));
        self::assertSame(2, $one->get('b'));
    }

    public function testManyOperationsAreFast(): void
    {
        mt_srand(0);
        $big = new LRUCache(1000);
        $started = hrtime(true);
        for ($i = 0; $i < 200_000; $i++) {
            $k = mt_rand(0, 4999);
            if ($i % 2 === 1) {
                $big->put($k, $i);
            } else {
                $big->get($k);
            }
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertCount(1000, $big);
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - aim for O(1) per operation', $elapsed),
        );
    }
}
