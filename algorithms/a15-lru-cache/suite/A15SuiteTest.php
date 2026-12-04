<?php

declare(strict_types=1);

namespace Exercises\A15;

require_once __DIR__ . '/A15.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A15 — LRU cache (algorithms/a15-lru-cache). */
final class A15SuiteTest extends TestCase
{
    private const float TIME_LIMIT = 1.0;

    /** @return iterable<string, array{class-string<LRUCache|ArrayLRUCache>}> */
    public static function caches(): iterable
    {
        yield 'LRUCache' => [LRUCache::class];
        yield 'ArrayLRUCache' => [ArrayLRUCache::class];
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testStartsEmpty(string $cacheClass): void
    {
        $cache = new $cacheClass(3);
        self::assertCount(0, $cache);
        self::assertSame(-1, $cache->get('missing'));
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testMissDoesNotChangeOrderOrSize(string $cacheClass): void
    {
        $cache = new $cacheClass(2);
        $cache->put(1, 1);
        $cache->put(2, 2);
        self::assertSame(-1, $cache->get(99));
        self::assertCount(2, $cache);
        $cache->put(3, 3); // 1 is still the least recently used
        self::assertSame(-1, $cache->get(1));
        self::assertSame(2, $cache->get(2));
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testUpdateDoesNotGrowOrEvict(string $cacheClass): void
    {
        $cache = new $cacheClass(2);
        $cache->put(1, 1);
        $cache->put(2, 2);
        $cache->put(1, 10);
        self::assertCount(2, $cache);
        self::assertSame(2, $cache->get(2));
        self::assertSame(10, $cache->get(1));
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testRepeatedUpdateOfOneKey(string $cacheClass): void
    {
        $cache = new $cacheClass(3);
        for ($value = 0; $value < 10; $value++) {
            $cache->put('a', $value);
        }
        self::assertCount(1, $cache);
        self::assertSame(9, $cache->get('a'));
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testFalsyValuesAreStored(string $cacheClass): void
    {
        $cache = new $cacheClass(4);
        $cache->put('zero', 0);
        $cache->put('empty', '');
        $cache->put('none', null);
        $cache->put('no', false);
        self::assertSame(0, $cache->get('zero'));
        self::assertSame('', $cache->get('empty'));
        self::assertNull($cache->get('none'));
        self::assertFalse($cache->get('no'));
        self::assertCount(4, $cache);
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testIntAndStringKeys(string $cacheClass): void
    {
        $cache = new $cacheClass(4);
        $cache->put(1, 'int');
        $cache->put('1a', 'string');
        $cache->put('', 'empty string');
        $cache->put(0, 'zero');
        self::assertSame('int', $cache->get(1));
        self::assertSame('string', $cache->get('1a'));
        self::assertSame('empty string', $cache->get(''));
        self::assertSame('zero', $cache->get(0));
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testNumericStringAndIntAreTheSameKey(string $cacheClass): void
    {
        // Python's tuple key and its "1" vs 1 distinction have no PHP counterpart: keys are int|string and PHP
        // treats "1" and 1 as one key. This checks the closest thing, that such a key is one entry, not two.
        $cache = new $cacheClass(2);
        $cache->put(1, 'int');
        $cache->put('1', 'string');
        self::assertCount(1, $cache);
        self::assertSame('string', $cache->get(1));
        self::assertSame('string', $cache->get('1'));
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testCapacityOneUpdateThenInsert(string $cacheClass): void
    {
        $cache = new $cacheClass(1);
        $cache->put('a', 1);
        $cache->put('a', 2);
        self::assertSame(2, $cache->get('a'));
        $cache->put('b', 3);
        self::assertSame(-1, $cache->get('a'));
        self::assertSame(3, $cache->get('b'));
        self::assertCount(1, $cache);
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testInstancesAreIndependent(string $cacheClass): void
    {
        $first = new $cacheClass(2);
        $second = new $cacheClass(2);
        $first->put('a', 1);
        self::assertSame(-1, $second->get('a'));
        self::assertCount(0, $second);
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testRandomOperationsMatchModel(string $cacheClass): void
    {
        $rng = new Randomizer(new Mt19937(15));
        foreach ([1, 2, 3, 5, 8] as $capacity) {
            $cache = new $cacheClass($capacity);
            $model = new Model($capacity);
            for ($step = 0; $step < 2000; $step++) {
                $key = $rng->getInt(0, $capacity * 2 - 1);
                if ($rng->getInt(0, 1) === 0) {
                    $cache->put($key, $step);
                    $model->put($key, $step);
                } else {
                    self::assertSame($model->get($key), $cache->get($key), "capacity $capacity, step $step");
                }
                self::assertSame(count($model), count($cache));
            }
        }
    }

    public function testLruCacheUsesItsOwnLinkedList(): void
    {
        $class = new \ReflectionClass(LRUCache::class);
        $lines = file((string) $class->getFileName());
        $source = implode('', array_slice($lines, $class->getStartLine() - 1, $class->getEndLine() - $class->getStartLine() + 1));
        foreach (['array_key_first', 'array_key_last', 'SplDoublyLinkedList', 'SplQueue', 'SplStack'] as $forbidden) {
            self::assertStringNotContainsString($forbidden, $source, 'LRUCache must use an array and a linked list of your own');
        }
    }

    /** @param class-string<LRUCache|ArrayLRUCache> $cacheClass */
    #[DataProvider('caches')]
    public function testLargeCapacityIsFast(string $cacheClass): void
    {
        // Moving keys around in a plain list costs O(capacity) per operation.
        $rng = new Randomizer(new Mt19937(150));
        $keys = [];
        for ($i = 0; $i < 300_000; $i++) {
            $keys[] = $rng->getInt(0, 99_999);
        }
        $cache = new $cacheClass(50_000);
        $started = hrtime(true);
        foreach ($keys as $i => $key) {
            if ($i % 2 === 1) {
                $cache->put($key, $i);
            } else {
                $cache->get($key);
            }
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertCount(50_000, $cache);
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - aim for O(1) per operation', $elapsed),
        );
    }
}

/** Plain list, least recently used first: slow but obviously right. */
final class Model implements \Countable
{
    /** @var list<array{int|string, mixed}> */
    private array $items = [];

    public function __construct(private readonly int $capacity)
    {
    }

    public function get(int|string $key): mixed
    {
        foreach ($this->items as $i => [$k, $v]) {
            if ($k === $key) {
                unset($this->items[$i]);
                $this->items[] = [$k, $v];
                $this->items = array_values($this->items);
                return $v;
            }
        }
        return -1;
    }

    public function put(int|string $key, mixed $value): void
    {
        $this->items = array_values(array_filter($this->items, static fn(array $item): bool => $item[0] !== $key));
        $this->items[] = [$key, $value];
        if (count($this->items) > $this->capacity) {
            array_shift($this->items);
        }
    }

    public function count(): int
    {
        return count($this->items);
    }
}
