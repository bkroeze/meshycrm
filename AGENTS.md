# Idea for MeshyCRM

I want to make a local-first, securely-mesh-aware, fast, natively [AXI](https://github.com/kunchenguid/axi) compatible CRM for managing contacts, leads, and sales, which is the typical offering.

But beyond that, I want to make it usable for individuals, even if not for direct business purposes. Everyone needs to manage their friend list, remembering birthdays and important dates. Having an Agent compatible system that can easily be polled for interesting things like that, and also do things like inform the agent of relationships between contacts.

Lastly, I don't think it is much of a stretch to consider various services as "contacts", even local services. Configuration notes, etc, could be tracked.  This could even do things like note the authors of those services (via GitHub attribution), and open a contact on them.

The Mesh part is the idea that if we have good ACLs and permission schemes, perhaps roles, we can have the different instances of MeshyCRM mesh together, allowing easy data sharing of permissioned/filtered information between the different instances.  This way, the instance itself represents the "user", and it simply never sees data it is not allowed to see - no private data passes the wire.

Of course, we will want encryption of data in transit and at rest.

I'm not thinking it would be useful to wire in an LLM at all, I would rather the app be useful for them, and for automation processes, but not for generating responses to user queries.  It should be a high goal to make behavior like filtering/categorizing via an external service easy and natural. This way, we can have various automations that do use agents and llms and cron jobs to automate tasks and respond to events.
