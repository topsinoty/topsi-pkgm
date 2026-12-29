$version: "2"

namespace os.packages

use os.types#Id
use os.types#InstanceId
use os.types#Interrupted
use os.types#Manifest
use os.types#ModuleId
use os.types#Outcome
use os.types#Reason
use os.types#Rejected

/// Optional package manager implemented as an ordinary module. Every operation is refused with DENIED for a caller that policy does not allow.
service Packages {
    version: "0.6.0"
    operations: [
        Install
        Allow
        Resume
        ListInstalled
        Describe
        Start
        Remove
    ]
    errors: [
        Rejected
        Interrupted
    ]
}

/// Retain a verified complete artifact without execution. It takes the place of an installed module with the same manifest name, which must be allowed again. Refused with BUSY while the module it would replace runs, and as Loader.Inspect is.
@idempotent
operation Install {
    input := {
        @required
        artifact: Blob
    }

    output := {
        @required
        module: ModuleId
    }
}

/// Remember that the visitor approves what an installed module needs, and make it ready to run. Refused with MISSING for a module that is not installed, INVALID when its retained bytes are damaged, and as Loader.Load is.
@idempotent
operation Allow {
    input := {
        @required
        module: ModuleId
    }
}

/// Make the first allowed module whose name follows the given one ready to run again in this epoch, and return its name, or nothing after the last. The reason says why it could not be made ready, and the outcome that this was interrupted. It approves nothing the visitor has not, so any linked caller may use it. Boot calls it until nothing is returned.
@idempotent
operation Resume {
    input := {
        after: Id
    }

    output := {
        name: Id

        reason: Reason

        outcome: Outcome
    }
}

/// Return installed IDs in lexical order.
@readonly
operation ListInstalled {
    output := {
        @required
        modules: ModuleIds
    }
}

/// Read an installed manifest. Refused with MISSING for a module that is not installed and INVALID when its retained bytes are damaged.
@readonly
operation Describe {
    input := {
        @required
        module: ModuleId
    }

    output := {
        @required
        manifest: Manifest
    }
}

/// Stage from retained bytes and request activation. Refused with MISSING for a module that is not installed, INVALID when its retained bytes are damaged, and as Loader.Load and Loader.Activate are.
@idempotent
operation Start {
    input := {
        @required
        module: ModuleId
    }

    output := {
        @required
        instance: InstanceId
    }
}

/// Release the inactive installation and unreferenced contents. Refused with MISSING for a module that is not installed and BUSY while an instance of it is active.
operation Remove {
    input := {
        @required
        module: ModuleId
    }
}

list ModuleIds {
    member: ModuleId
}
