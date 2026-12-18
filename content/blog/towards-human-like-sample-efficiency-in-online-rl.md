---
title: How Can We Get Human-Like Sample Efficiency in Online RL?
slug: how-can-we-get-human-like-sample-efficiency-in-online-rl
aliases:
  - /blog/towards-human-like-sample-efficiency-in-online-rl/
publishedAt: 2026-12-03
draft: false
excerpt: >-
  My analysis of why online RL needs millions of steps to learn and how
  ARC-AGI-3 can save the day.
---
> What do you think is the biggest bottleneck to achieving human-like sample efficiency in online RL?

In short, my answer is that online RL relies on primitive-step gradient updates that degrade under plasticity loss and representation instability, rather than continually learning temporally abstract world models that enable fast planning over reusable skills. We can already see this gap play out on zero-instruction interactive benchmarks like [ARC-AGI-3](https://arcprize.org/arc-agi/3), where novel mechanics, sparse feedback, and a human-scale action budget make brute-force reinforcement learning impossible. The fact that frontier reasoning models have already saturated ARC-AGI-3 does not mean online RL is solved. To me, it  proves the point. Frontier models did not beat it with primitive-step gradient updates, they beat it by inferring dynamics and planning at inference time.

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

I want to start with a personal example. In the house I grew up in, we had a beautiful fireplace in our living room. The flames would flicker between blues and oranges, and after running for a while, the artificial logs glowed hot behind the glass. During colder winters, everyone in the house would usually hang out around it.

One night, my Dad and I were sitting by the fireplace while I stared at the fire. Somehow reading my mind, he told me not to touch the fire. He even repeated himself. To no avail, I fully extended every finger on both hands and pressed them firmly against the glass.

For a brief moment, nothing happened. About one second later, searing pain shot down every fingertip. Not a good experience and I ended up with blisters on each finger.

From that single sampled experience, I knew never to do that again. And just as important, that knowledge transferred to beyond that living room. It was a simple rule that anything hot, glowing, or on fire = pain. This "heuristic" covered more than just one specific glass panel.

Little did I know that this would be a good learning experience, and way for me to better understand human-like sample efficiency. Two things happened on a "technical level" that the brain does ++automatically++. 

- **One-shot credit assignment across a delay:** The pain did not arrive the instant my fingers hit the glass. Even with a clear delay between the action and the consequence, my brain connected the cause to the outcome after a single "trial".
- **Causal generalization:** One painful interaction produced a transferable rule about heat. I did not need to touch a hot stove, a campfire, and a glowing coal separately to learn that fire burns skin.

![One fireplace burn teaches a person to avoid other sources of heat, while a basic RL agent learns to avoid the fireplace through repeated trials.](/blog/sample-efficiency/d1-one-experience-v-repeated-trial-and-error.JPG)

## Why Basic Online RL Keeps Touching the Glass

Now I want to compare that to how RL works at its most basic level. I like using tabular Q-learning because it is a relatively simple concept after spending enough time studying it. The agent maintains a lookup table that stores a value $Q(s, a)$ for every state $s$ and action $a$. This represents the expected cumulative future reward of taking action $a$ in state $s$ and acting optimally afterward. After each step in the environment, the agent sees a reward $r$ and a next state $s'$, then updates its table using the following rule:

$$Q(s, a) \leftarrow Q(s, a) + \alpha \Big( r + \gamma \max_{a'} Q(s', a') - Q(s, a) \Big)$$

To converge on an accurate Q-function, the agent must cycle through state transitions over and over again so that reward information propagates through the table. It has to keep touching the glass to understand that action is a bad idea. 

One small technical detail you might think of is setting our alpha to 1. Then we can say that our living room is deterministic, and the agent should learn the burn in one single shot. However, this still falls short in a few ways. 

1. **Delayed credit propagation:** Because the pain arrives after a delay, the initial decision to reach for the glass and the moment the burn registers are separated by intermediate timesteps ($s_t \rightarrow s_{t+1} \rightarrow \dots \rightarrow s_{t+k}$). A standard one-step temporal difference update only pushes that negative reward backward by a single step per visit. Connecting the initial reach to the delayed burn requires repeated traversals through the same sequence, unless you add extra machinery like eligibility traces or multi-step backups.
2. **No generalization:** Every state-action pair $(s, a)$ lives in an isolated cell of a lookup table. Learning that pressing your hands against this specific fireplace glass = bad does not translate to a stove top or open flame. Without *shared structure* across states, the agent has to get burned in every new situation from scratch.

![Reach, touch, wait, then feel pain. Across three passes, the penalty propagates backward from waiting to touching to reaching.](/blog/sample-efficiency/d2-delayed-credit-assignment.JPG)

## What is Online RL?

before I move on how modern deep RL tries to solve the limitations I posed above, I want to explain online RL vs. offline RL, and continue only with online RL. 

**It is all about where the experience comes from.**

**Online RL** works as an interactive loop. The agent uses its current policy to choose actions, generate fresh experience, and update its knowledge on the fly. Because of that loop, the agent has to explore, assign credit to actions over time, and stay stable while its changing policy continuously shifts the data it sees. It is like sitting down to play Tetris yourself. You hold the controller, test different moves, see what clears lines and what ruins your board, and adjust your play in real time.

**Offline RL** removes that loop and learns from a static dataset instead. The agent never interacts with the environment during training and only sees a fixed, pre-collected dataset $\mathcal{D}$ of past trajectories. Because it cannot test new actions in real time, its main bottlenecks are distributional shift and avoiding bad extrapolations on actions that never appeared in the dataset. Using the same Tetris analogy, offline RL is like trying to learn the game purely by watching recorded replays of other people playing, without ever touching the controller. You can study their moves all day, but you cannot test a new strategy yourself, and guessing what happens on a board state no one in the recordings ever reached is risky.

![Online RL learns by playing Tetris and getting new experience. Offline RL learns from a fixed set of recorded games.](/blog/sample-efficiency/d3-online-vs-offline-rl.JPG)

## Why Deep Online RL Still Learns Slowly

Now that we have narrowed our focus to online RL, we still have the tabular problem to solve. Like most things in AI, the obvious fix is to slap a deep neural network on it. Instead of storing a separate entry for every state-action pair, we replace the lookup table with a neural network $Q_\theta(s, a)$ controlled by a set of shared, tunable weights $\theta$. In RL terms, we parameterize the value function. Now, when the agent learns that glowing glass hurts, a single gradient update adjusts those shared weights so the lesson can generalize to stoves, ovens, and campfires.

In practice, modern deep online RL still burns through TONS of environment steps to master games that humans pick up in minutes. Swapping a lookup table for a neural network solves the memory explosion in massive or continuous state spaces, but as with everything in engineering, there are tradeoffs. It introduces three hard optimization dynamics:

1. Primitive-step gradient updates
2. Representation instability
3. Plasticity loss

## 1. Primitive-Step Gradient Updates

When you sit down to play Tetris, you do not plan out every individual button tap. You look at the board and think, "Rotate L-piece and drop into the gap on the left". For us, that is a single decision. 

However, standard online RL does not operate at this level. It runs at a much more granular level where it chooses actions like `left`, `right`, `rotate`, `drop` based on **each** frame of input. In other terms, a single human decision gets shredded into dozens on primitive steps, and this hurts learning in 3 ways. 

**Stretched Credit Assignment**

If placing that L-piece takes 15 button presses, and you only get +1 reward for clearing the line on step 15, then steps 1 - 14 effectively get "no immediate reward". the reward has to propagate starting at 15 and work its ways backward like a game of telephone. At each hop, the signal of that reward is shrunk by gamma and distorded by estimation error. We need the learning agent to reason at the high level skill/goal like "place the L-peice in column 9, orientation 2" to collapse that 15-step sequence into a single transition where credit assignment becomes immediate. 

![Two ways to place a Tetris piece and clear a line: a sequence of button presses with delayed credit or a single skill-level decision.](/blog/sample-efficiency/d4-primitive-actions-vs-skills.JPG)

**Gradient Variance**

Primitive steps drive up gradient variance in policy-based methods like PPO. At the core, these algo's learn by blindly rewarding the entire sequence of actions that led to the good outcome. If a sequence ends better than expected, the agent essentially says, "Whatever I just did during that sequence, update my weights to do all of it more often."

This is shown in the math equation for PPO, below is just a section that is the core mechanism the optimizer tries to push up across a single sequence of steps. 

You can see the core mechanism in the score the optimizer tries to push up across a single sequence of steps:

$$\sum_{t=0}^{H} \log \pi_\theta(a_t \mid s_t) \cdot \hat{A}_t$$

You only need to read three pieces here:

- $\log \pi_\theta(a_t \mid s_t)$ represents the probability of taking action $a_t$ in state $s_t$.
- $\hat{A}_t$ is the advantage, which asks whether things turned out better or worse than expected. Positive advantage = optimizer pushes action probability up. Negative = pushes probability of action down.
- $\sum_{t=0}^{H}$ adds this update across every single primitive step in the sequence.

Now imagine playing Tetris under this rule. Suppose it takes 50 button presses to place a piece and clear a line. Maybe 8 of those presses actually lined up the block, 38 were empty frames while it fell, and 4 were dumb mistakes where you panicked and tapped `left, right, left, right`. Because the line cleared, the update rewards the whole sequence. Those useless `left, right` taps hitchhike on the winning move, just like the kid in a group project who does zero work and still walks away with an A.

Because every sequence bundles a few smart moves with dozens of noisy hitchhikers, the learning signal jitters wildly from game to game. In RL, that jitter is called **gradient variance**. The only way to separate the 8 good presses from the random noise is to lean on the Law of Large Numbers. You play thousands of games so the random mistakes eventually cancel each other out and the true good moves surface in the average.

## 2. Representation Instability

I want to keep this section brief. We have already gone over why primitive-step gradient updates make human-like sample efficiency so hard, and I do not want to just keep piling on reasons. Representation instability, however, is too important to skip.

I like to compare it to regular machine learning—even something as simple as linear regression. There, you have static data points and you are trying to find the line of best fit. You keep tweaking parameters, checking your MSE, and dialing in a closer fit. Because the data never moves, you can eventually settle on a solid, generalizable line.

Online RL is much different. Going back to Tetris, when you do well, you pass levels and the game gets harder. The data is not static; while the overall rules stay the same, the difficulty and variety of the boards constantly change. Our agent can try to adjust, but again, it is hard, and it has to make those adjustments at a tiny scale. On top of that, as the game goes on, the agent's earliest moves can go "stale" and get overwritten by newer techniques built for harder challenges. Because a neural network has a fixed size, learning starts to feel like a sliding window—adapting to what is in front of you can cause you to forget what you learned earlier.

![Early and later feature spaces show the same triangle, square, and star moving to different positions during training.](/blog/sample-efficiency/d5-representation-instability.JPG)

## 3. Plasticity Loss

First, let's define it simply: plasticity loss is the gradual loss of a neural network's ability to learn from new information over time. It is different from forgetting, which is overwriting old knowledge. Here, the network's weights "harden" so it can no longer learn new things effectively, even when the feedback is clear.

To visualize this, think about an early RL agent. It spends a ton of time being bad—making random moves, dying fast, and collecting low-quality data. It takes thousands of gradient updates just to start recognizing basic patterns and slowly improve. As it keeps reinforcing those early lessons, the network eventually becomes rigid and struggles to adapt when the environment shifts.

I think of it like a simple Beta prior in Bayesian statistics. You start at $\text{Beta}(1, 1)$ with a 50% mean, where every new observation easily shifts your estimate. After thousands of samples, though, your belief is so locked in that adding a new batch of data barely moves the needle. It has hardened. Under the hood, this happens in neural networks through mechanisms like [dead neurons](https://www.nature.com/articles/s41586-024-07711-7) and [runaway weights](https://www.nature.com/articles/s41586-024-07711-7). A network that has been training for a long time can actually learn slower than a brand-new, randomly initialized one.

![As new-task samples accumulate, a fresh network improves quickly while a network with plasticity loss improves only slightly.](/blog/sample-efficiency/d6-plasticity-loss.JPG)

## The Case for Temporally Abstract World Models

Incoming Yann LeCun world model take.

If primitive-step gradient updates, representation instability, and plasticity loss are the bottlenecks holding online RL back, then the answer is not just to keep bolting stabilizers onto model-free algorithms. We need to change *what* the agent is actually learning and *how* it makes decisions. Instead of relying on brute-force trial and error to slowly bend a single set of weights toward a reward, we need agents that continually learn **temporally abstract world models** and plan over **reusable skills**.

### Learning How the World Works

It starts with the world model. Standard model-free RL throws away almost all of the information in an experience. It only cares about the scalar reward signal. A world model flips that by learning the actual dynamics of the environment: *if I do X in this situation, what happens next?*

> Even when the reward is zero, every single step gives the agent rich feedback about how the world behaves.

Going back to the fireplace, I did not just update a value function for one specific panel of glass. I updated an internal causal model of heat. Once you have a model like that, you can simulate outcomes in your head instead of burning real-world steps (or fingertips) to learn the same lesson over and over.

### Temporal Abstraction and Reusable Skills

Predicting the world one frame and one button-press at a time is too slow. Humans do not plan in milliseconds. We think in chunks. In Tetris, you are not planning fifty individual button taps. You are choosing a single high-level skill like *"rotate the L-piece and drop it into the gap on the left."*  
When a world model operates at the level of skills rather than primitive actions, three things happen:

- **Shorter credit assignment:** A 50-step sequence collapses into a single transition, making it obvious which decision caused the outcome.
- **Lower gradient variance:** All those noisy "group project hitchhiker" moves vanish from the learning signal.
- **Modularity:** Once you learn a skill, you can snap it together with other skills to solve brand-new problems instead of relearning from scratch.

### Fast Planning at Inference Time

Put a world model and a library of skills together, and you unlock a superpower: **fast planning at inference time**. In standard deep RL, the only way to adapt to a new situation is to run gradient descent and hope your weights $\theta$ shift in the right direction without breaking everything else.

With a world model, the agent can mentally chain a few skills together, check the predicted outcomes, and pick the best path *before* taking a single step. That directly sidesteps both representation instability and plasticity loss. You are no longer hammering a single monolithic network with noisy policy gradients just to survive a harder level, so you are not constantly overwriting old moves or hardening your weights. Over time, the agent can **continually** expand its world model and add new skills to its library without losing the ability to adapt.

![An agent imagines three paths in its world model, identifies the one that succeeds, and then acts to reach the goal.](/blog/sample-efficiency/d7-world-model.JPG)

## What ARC-AGI-3 Already Proved

This brings us right back to where we started. Classic RL benchmarks let primitive-step agents hide behind millions of frames and dense rewards. Zero-instruction interactive benchmarks like **ARC-AGI-3** strip away those crutches with novel mechanics, sparse feedback, and a human-scale action budget.

You might point out that frontier LLMs have already saturated ARC-AGI-3. To me, this does not mean we have solved human-like sample efficiency in online RL. Instead, it is proof that the mechanics we just talked about work.

Look at how that benchmark was cracked.

- **What failed:** Standard model-free online RL could not touch it. You simply cannot brute-force a novel, sparse-reward environment with primitive-step gradient updates.
- **What worked:** Frontier reasoning models probed the environment, inferred the hidden rules on the fly, and planned ahead at inference time.

Still, there is a massive gap left between an LLM solving a grid puzzle and true continual online RL. Those models rely on huge pretrained priors and ephemeral context windows. Once the episode ends, everything they learned about that world vanishes. They are not continually updating a persistent world model or building a library of reusable skills that carry over into open-ended, high-dimensional environments.

To truly close the gap to human-like sample efficiency, an online RL agent needs to do all four things natively and continually:

1. Probe the environment to gather information.
2. Rapidly infer how the world works.
3. Abstract out reusable skills that persist across tasks.
4. Plan over long horizons without relying on a context window as a crutch.

Until our online RL agents can do that, they are going to keep touching the hot glass.