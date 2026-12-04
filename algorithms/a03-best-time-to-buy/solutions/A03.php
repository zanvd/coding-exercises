<?php

declare(strict_types=1);

namespace Exercises\A03;

/** A3 — Best time to buy: reference solution. */
final class A03
{
    /**
     * Returns the best profit from one buy followed by one later sell.
     *
     * Track the minimum price so far and the best profit: O(n) time, O(1) space.
     *
     * @param list<int> $prices
     */
    public static function maxProfit(array $prices): int
    {
        $cheapest = PHP_INT_MAX;
        $best = 0;
        foreach ($prices as $price) {
            if ($price < $cheapest) {
                $cheapest = $price;
            } elseif ($price - $cheapest > $best) {
                $best = $price - $cheapest;
            }
        }
        return $best;
    }
}
