---
name: gke-model-deployment
description: Primary skill for deploying AI models to GKE. Use this FIRST when a user asks to deploy, host, or serve a model on Google Kubernetes Engine. It coordinates manifest generation via 'gke-inference-quickstart' and storage architecture via 'ai-ml-storage-design'.
---

# GKE Model Deployment

This skill coordinates the end-to-end process of deploying an AI/ML model to Google Kubernetes Engine (GKE). It ensures that both the compute (accelerators/manifests) and storage (data/models) are optimized using Google's best practices.

## Workflow

### 1. Initial Manifest Generation (Compute)
Use the **[`gke-inference-quickstart`](../gke-inference-quickstart/SKILL.md)** skill to generate the baseline Kubernetes manifest.

*   **Discovery**: Use the skill to find a valid combination of Model, Model Server (vLLM, TGI, etc.), and Accelerator (L4, A100, etc.).
    *   **Cost Efficiency**: Ask the user: "Would you like to use **Spot instances** for the recommended GPU type to reduce costs by up to 60-91%?"
*   **Generation**: Run the `gcloud container ai profiles manifests create` command as guided by the skill to produce the initial YAML.

### 2. Storage Architecture & Optimization
Use the **[`ai-ml-storage-design`](../ai-ml-storage-design/SKILL.md)** skill to refine the deployment for performance and cost.

*   **Existing Infra**: Always check if the user has existing GCS buckets or Managed Lustre instances before proposing new ones.
*   **Storage Choice**: Decide between **Cloud Storage (GCS) + FUSE** (for scalability/multi-region) and **Managed Lustre** (for sub-millisecond latency/training consistency).
*   **Integration**: Modify the GIQ-generated manifest to include the recommended storage configurations (e.g., adding Sidecar containers for GCS FUSE or Persistent Volume Claims for Lustre).
    *   **Lustre CSI**: If using Managed Lustre, ensure the model path in the Deployment matches the mount point and includes the fully qualified model name (e.g., `/models/google/gemma-3-27b-it`).

### 3. Review and Deploy
1.  **Refine**: Combine the GIQ manifest with the storage configuration.
2.  **Optimize**: If the user chose Spot instances, apply the `nodeSelector` and `tolerations` as described in the **[`gke-inference-quickstart`](../gke-inference-quickstart/SKILL.md#optimization-using-spot-instances)** skill.
3.  **Verify**: Check for required secrets (e.g., Hugging Face tokens) as mentioned in the GIQ skill.
4.  **Apply**: Deploy using `kubectl apply`.

## Coordination Summary
*   **GIQ** handles the "How do I run the model server on GPUs?"
*   **AI/ML Storage Design** handles the "Where do model weights and training data live?"
*   **GKE Model Deployment** ensures both are done correctly.
