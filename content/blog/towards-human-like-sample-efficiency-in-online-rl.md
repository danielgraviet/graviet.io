---
title: Towards Human-Like Sample Efficiency in Online RL
publishedAt: 2026-12-03
draft: true
excerpt: >-
  My analysis of why online RL needs millions of steps to learn and how
  ARC-AGI-3 can save the day.
---
> What do you think is the biggest bottleneck to achieving human-like sample efficiency in online RL?

In short, my answer is that online RL relies on primitive-step gradient updates that degrade under plasticity loss and representation instability, rather than continually learning temporally abstract world models that enable fast planning over reusable skills. I think testing this gap can be done with zero-instruction interactive benchmarks. Specifically, ARC-AGI-3, where novel mechanics and sparse feedback force the learner to infer dynamics and plan over long horizons with human-scale action budget. 

In this essay, I want to go through my argument step by step. 

1. Ground what human-like sample efficiency looks like
2. Compare human-like sample efficiency with how classic tabular RL learns from experience.
3. Explain boundary between online and offline RL
4. Dig into mechanics that slow down modern deep online RL:
   1. primitive step updates
   2. representation instability
   3. plasticity loss
5. Present a cass for continually learning temporally abstract world models that plan over reusable skills.

## What Does Human-Like Sample Efficiency Look Like?

I want to start with a personal example. In the house I grew up in, we had a beautiful fireplace in our living room. The flames flickered between blues and deep oranges, and after running for a while, the artificial logs glowed hot behind the glass. During colder winters, everyone in the house would usually hang out around it.

One night, my Dad and I were sitting by the fireplace while I stared at the dancing flames. Somehow reading my mind, he told me not to touch the fire. He even repeated himself. To no avail, I fully extended every finger on both hands and pressed them firmly against the glass.

For a brief moment, nothing happened. About one second later, searing pain shot down every fingertip. Not a good experience and I ended up with blisters on each finger. &lt;joke about a mob boss or trying to go off grid by burning my fingerprints&gt;

From that single sampled experience, I knew never to do that again. And just as important, that knowledge transferred to beyond that living room. It was a simple rule that anything hot, glowing, or on fire = pain. This "heuristic" covered far more than just one specific glass panel.

Little did I know that this would be a good learning experience, and way for me to better understand human-like sample efficiency. Two things happened on a "technical level" that the brain does ++automatically++. 

- **One-shot credit assignment across a delay:** The pain did not arrive the instant my fingers hit the glass. Even with a clear delay between the action and the consequence, my brain connected the cause to the outcome after a single trial.
- **Causal generalization:** One painful interaction produced a transferable rule about heat. I did not need to touch a hot stove, a campfire, and a glowing coal separately to learn that fire burns skin.

## Why Basic Online RL Keeps Touching the Glass

Now I want to compare that to how RL works at its most basic level. I like using tabular Q-learning because it is a relatively simple concept after spending enough time studying it. The agent maintains a lookup table that stores a value $Q(s, a) for every state s and action a. This represents the expected cumulative future reward of taking action a in state s and acting optimally afterward. After each step in the environment, the agent sees a reward $r$ and a next state $s'$, then updates its table using the following rule:

$$Q(s, a) \\leftarrow Q(s, a) + \\alpha \\Big( r + \\gamma \\max\_{a'} Q(s', a') - Q(s, a) \\Big)$$

To converge on an accurate Q-function, the agent must cycle through state transitions over and over again so that reward information propagates through the table. It has to keep touching the glass to conclude that action is a bad idea. 

One small technical detail you might think of is setting our alpha to 1. Then we can say that our living room is deterministic, and the agent should learn the burn in one single shot. However, this still falls short in a few ways. 

1. **Delayed credit propagation:** Because the pain arrives after a delay, the initial decision to reach for the glass and the moment the burn registers are separated by intermediate timesteps ($s\_t \\rightarrow s\_{t+1} \\rightarrow \\dots \\rightarrow s\_{t+k}$). A standard one-step temporal difference update only pushes that negative reward backward by a single step per visit. Connecting the initial reach to the delayed burn requires repeated traversals through the same sequence, unless you add extra machinery like eligibility traces or multi-step backups.
2. **No generalization:** Every state-action pair $(s, a)$ lives in an isolated cell of a lookup table. Learning that pressing your hands against this specific fireplace glass = bad does not translate to a stove top or open flame. Without *shared structure* across states, the agent has to get burned in every new situation from scratch.

## What is Online RL?

before I move on how modern deep RL tries to solve the limitations I posed above, I want to explain online RL vs. offline RL, and continue only with online RL. 

**It is all about where the experience comes from.**

**Online RL** works as an interactive loop. The agent uses its current policy to choose actions, generate fresh experience, and update its knowledge on the fly. Because of that loop, the agent has to explore, assign credit to actions over time, and stay stable while its changing policy continuously shifts the data it sees. It is like sitting down to play Tetris yourself. You hold the controller, test different moves, see what clears lines and what ruins your board, and adjust your play in real time.

**Offline RL** removes that loop and learns from a static dataset instead. The agent never interacts with the environment during training and only sees a fixed, pre-collected dataset $\\mathcal{D}$ of past trajectories. Because it cannot test new actions in real time, its main bottlenecks are distributional shift and avoiding bad extrapolations on actions that never appeared in the dataset. Using the same Tetris analogy, offline RL is like trying to learn the game purely by watching recorded replays of other people playing, without ever touching the controller. You can study their moves all day, but you cannot test a new strategy yourself, and guessing what happens on a board state no one in the recordings ever reached is risky.

## Why Deep Online RL Still Learns Slowly

Now that we have narrowed our focus to online RL, we still have the tabular problem to solve. Like most things in AI, the obvious fix is to slap a deep neural network on it. Instead of storing a separate entry for every state-action pair, we replace the lookup table with a neural network $Q\_\\theta(s, a)$ controlled by a set of shared, tunable weights $\\theta$. In RL terms, we parameterize the value function. Now, when the agent learns that glowing glass hurts, a single gradient update adjusts those shared weights so the lesson can generalize to stoves, ovens, and campfires.

In practice, modern deep online RL still burns through TONS of environment steps to master games that humans pick up in minutes. Swapping a lookup table for a neural network solves the memory explosion in massive or continuous state spaces, but as with everything in engineering, there are tradeoffs. It introduces three hard optimization dynamics:

1. Primitive-step gradient updates
2. Representation instability
3. Plasticity loss

## 1. Primitive-Step Gradient Updates

When you sit down to play Tetris, you do not plan out every individual button tap. You look at the board and think, "Rotate L-piece and drop into the gap on the left". For us, that is a single decision. 

However, standard online RL does not operate at this level. It runs at a much more granular level where it chooses actions like `left`, `right`, `rotate`, `drop` based on **each** frame of input. In other terms, a single human decision gets shredded into dozens on primitive steps, and this hurts learning in 3 ways. 

**Stretched Credit Assignment**

If placing that L-piece takes 15 button presses, and you only get +1 reward for clearing the line on step 15, then steps 1 - 14 effectively get "no immediate reward". the reward has to propagate starting at 15 and work its ways backward like a game of telephone. At each hop, the signal of that reward is shrunk by gamma and distorded by estimation error. We need the learning agent to reason at the high level skill/goal like "place the L-peice in column 9, orientation 2" to collapse that 15-step sequence into a single transition where credit assignment becomes immediate. 

**Gradient Variance**

Primitive steps drive up gradient variance in policy-based methods like PPO. At the core, these algo's learn by blindly rewarding the entire sequence of actions that led to the good outcome. If a sequence ends better than expected, the agent essentially says, "Whatever I just did during that sequence, update my weights to do all of it more often."

This is shown in the math equation for PPO, below is just a section that is the core mechanism the optimizer tries to push up across a single sequence of steps. 

You can see the core mechanism in the score the optimizer tries to push up across a single sequence of steps:

$$\\sum\_{t=0}^{H} \\log \\pi\_\\theta(a\_t \\mid s\_t) \\cdot \\hat{A}\_t$$

You only need to read three pieces here:

- $\\log \\pi\_\\theta(a\_t \\mid s\_t)$ represents the probability of taking action $a\_t$ in state $s\_t$.
- $\\hat{A}\_t$ is the advantage, which asks whether things turned out better or worse than expected. Positive advantage = optimizer pushes action probability up. Negative = pushes probability of action down.
- $\\sum\_{t=0}^{H}$ adds this update across every single primitive step in the sequence.

Now imagine playing Tetris under this rule. Suppose it takes 50 button presses to place a piece and clear a line. Maybe 8 of those presses actually lined up the block, 38 were empty frames while it fell, and 4 were dumb mistakes where you panicked and tapped `left, right, left, right`. Because the line cleared, the update rewards the whole sequence. Those useless `left, right` taps hitchhike on the winning move, just like the kid in a group project who does zero work and still walks away with an A.

Because every sequence bundles a few smart moves with dozens of noisy hitchhikers, the learning signal jitters wildly from game to game. In RL, that jitter is called **gradient variance**. The only way to separate the 8 good presses from the random noise is to lean on the Law of Large Numbers. You play thousands of games so the random mistakes eventually cancel each other out and the true good moves surface in the average.