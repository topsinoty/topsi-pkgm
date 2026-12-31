$version: "2"

namespace os.kernel

use os.types#Amount
use os.types#Arguments
use os.types#Id
use os.types#Ids
use os.types#Interrupted
use os.types#Limits
use os.types#Needs
use os.types#ProcessId
use os.types#Rejected

/// Isolation, authority, communication and accounting. Initialize, Run, Deliver and Halt are the platform's: the bootloader calls Initialize once to hand over, and the host calls the other three. Every other operation is an ordinary call that the kernel checks against the caller's staged needs like any other. Every operation but Initialize is refused with CLOSED without a live epoch.
service Kernel {
    version: "0.7.0"
    operations: [
        Initialize
        Run
        Deliver
        Halt
        Stage
        Unstage
        Reserve
        Release
    ]
    errors: [
        Rejected
        Interrupted
    ]
}

/// Take over from the bootloader. Establish the epoch and its capacity, stage every seed with the needs it declares, then spawn the seed named init with the arguments, as Process.Spawn does. Refused with CONFLICT while an epoch is live, MISSING when no seed has the name init, and UNSUPPORTED for an image the platform cannot run.
operation Initialize {
    input := {
        @required
        epoch: Epoch
    }
}

/// Dispatch eligible threads for up to budget ticks, and say whether work is left. The host calls it whenever an event may make a thread eligible. It is refused with CLOSED once the process spawned as init has ended.
operation Run {
    input := {
        @required
        budget: Amount
    }

    output := {
        @required
        ready: Boolean
    }
}

/// Queue a call from the platform to the live process that serves the service, with the operation's encoded input, and return without waiting for it. Its outcome is discarded. Refused with MISSING when no live process serves it and CONFLICT when several do.
operation Deliver {
    input := {
        @required
        service: Id

        @required
        operation: Id

        @required
        payload: Blob
    }
}

/// Stop every process, consumers before the providers they call and the init last, within the transition bound, and reclaim all kernel state. Refused with CLOSED for any other epoch.
operation Halt {
    input := {
        @required
        epoch: Id
    }
}

/// Hold an image under a module name with its limits, the needs a process of it is granted and the services it serves, so that Process.Spawn can start it. Staging a name again replaces the earlier entry for processes spawned later.
@idempotent
operation Stage {
    input := {
        @required
        seed: Seed
    }
}

/// Forget a staged module. Processes already running keep running. Refused with MISSING for a name that is not staged.
@idempotent
operation Unstage {
    input := {
        @required
        module: Id
    }
}

/// Reserve capacity atomically within the process limit. Refused with MISSING for an unknown process, CLOSED for an ended one, DENIED for another process's account, INVALID for more than one of a resource other than memory, EXHAUSTED above a limit and BUSY while another process holds that resource.
operation Reserve {
    input := {
        @required
        process: ProcessId

        @required
        resource: Id

        @required
        amount: Amount
    }

    output := {
        @required
        lease: Id
    }
}

/// Invalidate the lease and restore capacity. Refused with CLOSED for a lease that is not held and DENIED for another process's lease.
operation Release {
    input := {
        @required
        lease: Id
    }
}

/// One epoch as the bootloader hands it over: its id, the capacity the profile allows, the seeds, the seed to spawn as init and its arguments.
structure Epoch {
    @required
    id: Id

    @required
    capacity: Capacity

    @required
    seeds: Seeds

    @required
    init: Id

    @required
    arguments: Arguments
}

/// A module the kernel can spawn: its name, image, limits, the needs its processes are granted, and the services it serves.
structure Seed {
    @required
    module: Id

    @required
    image: Image

    @required
    limits: Limits

    @required
    needs: Needs

    @required
    serves: Ids
}

list Seeds {
    member: Seed
}

/// What the profile allows the whole epoch, and the ceiling of any one process.
structure Capacity {
    @required
    limits: Limits

    @required
    memoryBytes: Amount

    @required
    threads: Amount

    @required
    outstandingCalls: Amount

    @required
    leases: Amount

    @required
    controlThreads: Amount

    @required
    queue: Amount

    @required
    maxPayloadBytes: Amount

    @required
    budget: Amount
}

/// What the platform makes a domain from.
structure Image {
    @required
    profile: Id

    @required
    contents: Blob

    @required
    bundles: Bundles
}

/// The bundle of each contract the module's artifact introduced.
list Bundles {
    member: Blob
}
