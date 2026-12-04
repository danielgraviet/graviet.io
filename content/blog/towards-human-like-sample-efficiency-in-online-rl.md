---
title: Towards Human-Like Sample Efficiency in Online RL
publishedAt: 2026-12-03
draft: true
excerpt: >-
  My analysis of why online RL needs millions of steps to learn and how
  ARC-AGI-3 can save the day.
---
> What do you think is the biggest bottleneck to achieving human-like sample efficiency in online RL?

In short, my answer is that online RL relies on primitive-step gradient updates that degrade under plasticity loss and representation instability, rather than continually learning temporally abstract world models that enable fast planning over reusable skills. I think testing this gap can be done with  zero-instruction interactive benchmarks. Specifically, ARC-AGI-3, where novel mechanics and sparse feedback force the learner to infer dynamics and plan over long horizons with human-scale action budget. 

In this essay, I want to go through my argument step by step. 

1. Ground what human-like sample efficiency looks like
2. Compare human-like sample efficiency with how classic tabular RL learns from experience. 
3. Explain boundary between online and offline RL
4. Dig into mechanics that slow down modern deep online RL: primitive step updates, representation instability, and plasticity loss. 
5. Present a cass for continually learning temporally abstract world models that plan over reusable skills. 

## What Does Human-Like Sample Efficiency Look Like? 

I want to start with a personal example. In the house I grew up in, we had a beautiful fireplace in our living room. The flames flickered between blues and deep oranges, and after running for a while, the artificial logs glowed hot behind the glass. During colder winters, everyone in the house would gather around it.

One night, my Dad and I were sitting by the fireplace while I stared at the dancing flames. Somehow reading my mind, he told me not to touch the fire. He even repeated himself. To no avail, I fully extended every finger on both hands and pressed them firmly against the glass.

For a brief moment, nothing happened. About one second later, searing pain shot down every fingertip. Not a good experience and I ended up with blisters on each finger. &lt;joke about a mob boss or trying to go off grid by burning my fingerprints&gt;

From that single sampled experience, I knew never to do that again. And just as important, that knowledge transferred to beyond that living room. ++I did not just learn to avoid pressing ten fingers against that specific glass panel. I built a simple, reusable rule that anything hot, glowing, or on fire = **pain**.++

Little did I know that this would be a good learning experience, and way for me to better understand human-like sample efficiency. Two things happened on a "technical level" that the brain does ++automatically++. 

- **One-shot credit assignment across a delay:** The pain did not arrive the instant my fingers hit the glass. Even with a clear delay between the action and the consequence, my brain bound the cause to the outcome after a single trial.
- **Causal generalization:** One painful interaction produced a transferable rule about heat. I did not need to touch a hot stove, a campfire, and a glowing coal separately to learn that fire burns skin.

## Why Basic Online RL Keeps Touching the Glass

Now I want to compare that to how RL works at its most basic level. I like using tabular Q-learning because it is a relatively simple concept after spending enough time studying it. The agent maintains a lookup table that stores a value $Q(s, a) for every state s and action a. This represents the expected cumulative future reward of taking action a in state s and acting optimally afterward. After each step in the environment, the agent sees a reward $r$ and a next state $s'$, then updates its table using the following rule:

$$Q(s, a) \\leftarrow Q(s, a) + \\alpha \\Big( r + \\gamma \\max\_{a'} Q(s', a') - Q(s, a) \\Big)$$

To converge on an accurate Q-function, the agent must cycle through state transitions over and over again so that reward information propagates through the table. It has to keep touching the glass to conclude that action is a bad idea. 

One small technical detail you might think of is setting our alpha to 1. Then we can say that our living room is deterministic, and the agent should learn the burn in one single shot. However, this still falls short in a few ways. 

1. **Delayed credit propagation:** Because the pain arrives after a delay, the initial decision to reach for the glass and the moment the burn registers are separated by intermediate timesteps ($s\_t \\rightarrow s\_{t+1} \\rightarrow \\dots \\rightarrow s\_{t+k}$). A standard one-step temporal difference update only pushes that negative reward backward by a single step per visit. Connecting the initial reach to the delayed burn requires repeated traversals through the same sequence, unless you add extra machinery like eligibility traces or multi-step backups.
2. **No generalization:** Every state-action pair $(s, a)$ lives in an isolated cell of a lookup table. Learning that pressing your hands against this specific fireplace glass = bad does not translate to a stove top or open flame. Without *shared structure* across states, the agent has to get burned in every new situation from scratch.

## What is Online RL?

before I move on how modern deep RL tries to solve these limitations, I want to explain online RL vs. offline RL, and continue only with online RL. 

**It is all about where the experience comes from.**

Online RL learning like a interactive loop. The agent uses its current policy to choose actions, generate experience, and update its knowledge. The agent has to explore, assign credit to actions over time, and stay stable while its policy is continuously shifts. 

Offline RL learning is like static dataset. The agent does not interact with the environment during training. It learns from this fixed, pre-collected dataset D of past trajectories. The agent cannot test new actions in real time so its main bottlenecks are distributional shift, and avoiding bad extrapolations on actions that never appeared in the dataset. 

## Why Deep Online RL Still Learns Slowly

Like most things, our problems will go away if we slap a deep neural network at it. Instead of storing each state-action pairs which do not generalize, we parameterize a value function $Q\_\\theta(s, a)$ with shared weights $\\theta$. Now, when the agent learns that glowing glass hurts, the gradient update adjusts shared features that can generalize to stoves, ovens, and campfires.

In practice, modern deep online RL still goes through TONS of environment steps to master games that a humans pick up in minutes. Going from tabular to a deep network helped with some storage issues (no longer need to store huge lookup table for complex environments or continuous action spaces), but with everything, there are tradeoffs. It introduced some hard optimization dynamics below

1. Primitive-step gradient updates
2. Representation instability
3. Plasticity loss

## 1. Primitive-Step Gradient Updates