---
title: A VMM From First Princples
publishedAt: 2026-11-28
draft: true
excerpt: "How would you build a VMM/hypervisor for managing VM's in the
  \"agentic era\"? What would you want to treat as first class primitives and
  what tradeoffs make sense? "
---
# What is a VMM/Hypervisor? 

A virtual machine monitor, more commonly known as a hypervisor acts as a resource manager. To me, you take a bare metal instance, say a machine with 8 CPU cores, 16 GB RAM, and 2 TB Disk. A VMM would take these resources and "manage" them for multiple virtual machines. I say "manage" just to keep up the analogy, but to me it is like smaller mini computers, the VM's, going to this VMM for these resources like RAM, Disk, compute time etc. 

There are 2 types of VMM's but I only want to talk about 1. 

1. Type 1 Bare Metal: This runs directly on physical hardware without a host operating system. Better performance and reliability. Good example would be KVM (kernel based virtual machine).
2. ~~Type 2 Hosted: Runs as application on operating system like Windows or Linux.~~

![](/images/posts/fc-diagram.png)

## Questions I Had

1. Is firecracker considered a VMM, or is it the actual VM itself? Firecracker is a program that creates a single virtual machine by interacting with the kernel virtual machine. So I would lean towards FC being a VMM. 
2. Can you bypass having a layer like FC and just interact with KVM itself to cut out the middle man? You can directly interact with KVM with `ioctl` commands like `KVM_CREATE_VM`. Then you would likely want to organize these commands to make them neat and orderly, and then boom, you are right back to Firecracker (or making your own version of it).
3. What is a good way to make these concepts intuitive? For me, I would break it down into this. *KVM* as **low-level API**. *Firecracker* as an **application built on top of that API**. *microVM* is the **running virtual computer built by that application.** 
4. Building off of point 3, because it can get confusing. Application is to database as to Firecracker is to KVM. You can swap out you application code and still use the same database. You can swap out Firecracker with QEMU and still use KVM. 

documentation for KVM [here](https://docs.kernel.org/virt/kvm/api.html)

