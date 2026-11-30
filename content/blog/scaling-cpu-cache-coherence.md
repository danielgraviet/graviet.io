---
title: Scaling CPU Cache Coherence
publishedAt: 2026-11-30
draft: false
excerpt: >-
  Just some notes to help me remember how CPUs maintain cache coherence at
  scale, why broadcast-based snooping becomes inefficient, and how
  directory-based protocols solve this problem.
---
## What is Cache Coherence?

Let's start with a super simple example. I have a CPU with 3 cores. I initialize a variable `x`, such that:

`x = 10`

This variable `x` is cached inside cores 1 and 2, but not core 3.

When core 1 needs variable `x`, it can quickly fetch it from its L1 cache. Same story for core 2.

![image.png](/images/posts/image.png)

But let's say core 1 wants to do some computation like:

`x = x + 1`

If core 1 were to update its cached copy without coordinating with the other cores, it would hold the correct value of `x`, while core 2 would still hold a stale value where it thinks `x = 10`.

![image.png](/images/posts/image-1.png)

This is the problem that cache coherence solves.

To solve this, early computer engineers developed snooping protocols. When core 1 wants to modify `x`, it broadcasts a message over a shared bus, essentially saying, "Hey, if you have a copy of `x` in your cache, invalidate it. I'm taking exclusive ownership."

Core 2 invalidates its copy. If it needs `x` again, it must fetch the latest value through the cache coherence system, whether that's from another core's cache, a shared cache, or main memory.

One small technical detail: CPUs don't actually track individual variables. They track cache lines, which are typically 64-byte blocks of memory. For simplicity, we'll keep using `x`.

Now, this works great for our toy example, but if you notice, this message also gets sent to core 3, which didn't even have the variable `x` stored. So we have **unnecessary coherence traffic and wasted hardware resources.**

We could have been saving that sweet juice for something else so that we're running at peak efficiency.

Honestly, this is one thing I love about computer engineering vs. typical software engineering: the absolute demand for peak efficiency.

## Scaling Problems

So now that we know how this works at a small scale, with a little bit of wasted computation, let's scale up to modern-day 2026 CPUs.

Take the recently introduced [Arm AGI CPU](https://www.arm.com/products/cloud-datacenter/arm-agi-cpu), which has up to 136 Neoverse V3 cores.

If only 2 cores have the variable `x` and we use a naive broadcast-based implementation of snooping, an invalidation request reaches 135 other cores, 134 of which don't even have a copy.

That's 134 unnecessary recipients for a single coherence operation.

But how can we solve this?

## LeetCode 101: HashMap

We use a hashmap. Kinda.

A cooler, slimmer version baked directly into the hardware. We can think of it as a directory.

`cache lines → cores`

Conceptually, it might look something like this:

```
x → [1, 4, 136]
y → [2, 16]
z → [12, 32, 64]
```

The directory tracks which cores hold copies of each cache line, along with information about its coherence state and ownership.

So now, instead of broadcasting a message to every core, we first consult the directory to see which cores actually hold a copy of that data in their cache.

Then we can send targeted invalidation messages to just those cores.

![image.png](/images/posts/image-4.png)

Going back to our 136-core CPU, instead of reaching 135 other cores, we only need to invalidate the copy held by the one other core.

We've reduced our invalidation fan-out from 135 cores to 1.

![image.png](/images/posts/image-3.png)

In terms of invalidation fan-out, we've essentially gone from O(N) to O(S), where N is the total number of cores and S is the number of cores sharing the cache line.

Of course, this isn't free. We now need additional hardware, metadata, directory lookups, and coordination between cores. Modern implementations can even distribute the directory across the chip to avoid creating a centralized bottleneck.

But as we continue to scale the number of cores on a CPU, this becomes a worthwhile trade-off.

This is known as **Directory-Based Cache Coherence.**

And this is how you scale cache coherence to many cores.