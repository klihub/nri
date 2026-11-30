/*
   Copyright The containerd Authors.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

package main

import (
	"testing"

	"github.com/containerd/nri/pkg/api"
)

func TestGetNetworkNamespace(t *testing.T) {
	for _, tc := range []struct {
		name     string
		pod      *api.PodSandbox
		expected string
	}{
		{
			name:     "nil pod",
			pod:      nil,
			expected: "<unreported>",
		},
		{
			name: "unreported with a path",
			pod: &api.PodSandbox{
				Linux: &api.LinuxPodSandbox{
					Namespaces: []*api.LinuxNamespace{
						{Type: api.NamespaceTypeNetwork, Path: "/run/netns/x"},
					},
				},
			},
			expected: "/run/netns/x <unreported>",
		},
		{
			name: "host network with a pinned path",
			pod: &api.PodSandbox{
				Linux: &api.LinuxPodSandbox{
					EffectiveNamespaces: []*api.LinuxNamespaceInfo{
						{
							Type: api.NamespaceTypeNetwork,
							Path: "/run/netns/host",
							Mode: api.NamespaceMode_NAMESPACE_NODE,
						},
					},
				},
			},
			expected: "/run/netns/host <host-network>",
		},
		{
			name: "host network without a path",
			pod: &api.PodSandbox{
				Linux: &api.LinuxPodSandbox{
					EffectiveNamespaces: []*api.LinuxNamespaceInfo{
						{Type: api.NamespaceTypeNetwork, Mode: api.NamespaceMode_NAMESPACE_NODE},
					},
				},
			},
			expected: "<host-network>",
		},
		{
			name: "pod network with a path",
			pod: &api.PodSandbox{
				Linux: &api.LinuxPodSandbox{
					EffectiveNamespaces: []*api.LinuxNamespaceInfo{
						{
							Type: api.NamespaceTypeNetwork,
							Path: "/run/netns/x",
							Mode: api.NamespaceMode_NAMESPACE_POD,
						},
					},
				},
			},
			expected: "/run/netns/x",
		},
		{
			// A VM sandbox has a network namespace of the pod. The runtime
			// has no path for it.
			name: "pod network without a path",
			pod: &api.PodSandbox{
				Linux: &api.LinuxPodSandbox{
					EffectiveNamespaces: []*api.LinuxNamespaceInfo{
						{Type: api.NamespaceTypeNetwork, Mode: api.NamespaceMode_NAMESPACE_POD},
					},
				},
			},
			expected: "<pod-network>",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := getNetworkNamespace(tc.pod); got != tc.expected {
				t.Fatalf("getNetworkNamespace: expected %q, got %q", tc.expected, got)
			}
		})
	}
}
