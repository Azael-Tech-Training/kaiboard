import * as pulumi from "@pulumi/pulumi";

export interface HostBindMountInputs {
    applicationUuid: string;
    fsPath: string;
    mountPath: string;
}

interface HostBindMountOutputs extends HostBindMountInputs {
    storageUuid: string;
}

interface CoolifyStorageItem {
    uuid?: string;
    id?: number;
    mount_path?: string;
    fs_path?: string;
    is_directory?: boolean;
}

function coolifyApiConfig(): { endpoint: string; headers: Record<string, string> } {
    const endpoint = (process.env.COOLIFY_ENDPOINT || "").replace(/\/+$/, "");
    const token = process.env.COOLIFY_TOKEN || "";
    if (!endpoint || !token) {
        throw new Error(
            "COOLIFY_ENDPOINT and COOLIFY_TOKEN environment variables are required for HostBindMount",
        );
    }
    const headers: Record<string, string> = {
        Authorization: `Bearer ${token}`,
        Accept: "application/json",
        "Content-Type": "application/json",
    };
    if (process.env.COOLIFY_CF_ACCESS_CLIENT_ID && process.env.COOLIFY_CF_ACCESS_CLIENT_SECRET) {
        headers["CF-Access-Client-Id"] = process.env.COOLIFY_CF_ACCESS_CLIENT_ID;
        headers["CF-Access-Client-Secret"] = process.env.COOLIFY_CF_ACCESS_CLIENT_SECRET;
    }
    return { endpoint, headers };
}

async function listStorages(applicationUuid: string): Promise<CoolifyStorageItem[]> {
    const { endpoint, headers } = coolifyApiConfig();
    const res = await fetch(`${endpoint}/api/v1/applications/${applicationUuid}/storages`, {
        method: "GET",
        headers,
    });
    if (!res.ok) {
        throw new Error(`GET storages failed (${res.status}): ${await res.text()}`);
    }
    const body = (await res.json()) as {
        file_storages?: CoolifyStorageItem[];
        persistent_storages?: CoolifyStorageItem[];
    };
    return body.file_storages ?? [];
}

const hostBindMountProvider: pulumi.dynamic.ResourceProvider = {
    async create(inputs: HostBindMountInputs): Promise<pulumi.dynamic.CreateResult> {
        const { endpoint, headers } = coolifyApiConfig();

        // Adopt an existing directory mount at the same mountPath if present.
        const existing = (await listStorages(inputs.applicationUuid)).find(
            (s) => s.mount_path === inputs.mountPath && s.fs_path === inputs.fsPath,
        );
        if (existing?.uuid) {
            const outs: HostBindMountOutputs = { ...inputs, storageUuid: existing.uuid };
            return { id: existing.uuid, outs };
        }

        const res = await fetch(`${endpoint}/api/v1/applications/${inputs.applicationUuid}/storages`, {
            method: "POST",
            headers,
            body: JSON.stringify({
                type: "file",
                is_directory: true,
                fs_path: inputs.fsPath,
                mount_path: inputs.mountPath,
            }),
        });
        if (!res.ok) {
            throw new Error(`POST host bind mount failed (${res.status}): ${await res.text()}`);
        }
        const created = (await res.json()) as { uuid?: string };
        let storageUuid = created.uuid ?? "";
        if (!storageUuid) {
            const after = (await listStorages(inputs.applicationUuid)).find(
                (s) => s.mount_path === inputs.mountPath && s.fs_path === inputs.fsPath,
            );
            storageUuid = after?.uuid ?? "";
        }
        if (!storageUuid) {
            throw new Error("Coolify created storage mount but did not return a storage UUID");
        }
        const outs: HostBindMountOutputs = { ...inputs, storageUuid };
        return { id: storageUuid, outs };
    },

    async diff(
        _id: string,
        olds: HostBindMountOutputs,
        news: HostBindMountInputs,
    ): Promise<pulumi.dynamic.DiffResult> {
        const replaces: string[] = [];
        if (olds.applicationUuid !== news.applicationUuid) replaces.push("applicationUuid");
        if (olds.fsPath !== news.fsPath) replaces.push("fsPath");
        if (olds.mountPath !== news.mountPath) replaces.push("mountPath");
        return {
            changes: replaces.length > 0,
            replaces,
            deleteBeforeReplace: true,
        };
    },

    async delete(id: string, props: HostBindMountOutputs): Promise<void> {
        const { endpoint, headers } = coolifyApiConfig();
        // Detaches the mount in Coolify; Coolify never deletes host paths outside its resource dir.
        const res = await fetch(
            `${endpoint}/api/v1/applications/${props.applicationUuid}/storages/${id}`,
            {
                method: "DELETE",
                headers,
            },
        );
        if (!res.ok && res.status !== 404) {
            throw new Error(`DELETE host bind mount failed (${res.status}): ${await res.text()}`);
        }
    },
};

export interface HostBindMountArgs {
    applicationUuid: pulumi.Input<string>;
    fsPath: pulumi.Input<string>;
    mountPath: pulumi.Input<string>;
}

/**
 * Manages a Coolify host-directory bind mount (e.g. /mnt/data/kaiboard -> /data)
 * via Coolify's /api/v1/applications/{uuid}/storages endpoint.
 */
export class HostBindMount extends pulumi.dynamic.Resource {
    public readonly applicationUuid!: pulumi.Output<string>;
    public readonly fsPath!: pulumi.Output<string>;
    public readonly mountPath!: pulumi.Output<string>;
    public readonly storageUuid!: pulumi.Output<string>;

    constructor(name: string, args: HostBindMountArgs, opts?: pulumi.CustomResourceOptions) {
        super(
            hostBindMountProvider,
            name,
            { ...args, storageUuid: undefined },
            opts,
        );
    }
}
