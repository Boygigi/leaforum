# K8S Guide
 
## Scale Deployments

If you want to pause development and scale down the deployments, you can use the following commands:

```bash
kubectl scale deployment leaforum --replicas=0
kubectl scale deployment mysql --replicas=0
kubectl scale deployment redis --replicas=0
```

If you want to scale them back up, you can use the following commands:

```bash
kubectl scale deployment leaforum --replicas=3
kubectl scale deployment mysql --replicas=1
kubectl scale deployment redis --replicas=1
```