import { goto, replaceState } from '$app/navigation';
import { navigating, page } from '$app/state';
import type { NodesMap, PanZoom, Vector2D } from './app.d.ts';
import { NODE_SIZE } from './constants.js';

/*
    Utilities for managing pan zoom. Keep this in the back of my head when reading my original comments as it's all a tad
    mathsy and required sitting down for a few hours to figure out.

    - CSS transforms are applied right to left -> transform: translate(X,Y) scale(Z); the scale is applied first.
      - If you pan, you are TRANSLATING from/to the origin. Therefore a pan with a value of 0 for X and Y is AT
        the origin as you have not panned away from anything. So that's transform: translate(0, 0).
   - The output of a CSS transform is a coordinate in Viewport space. AKA screen space.
 */

const zoomSmoothing = 8;
const zoomThreshold = 0.000001;

export function getDevicePixelRatio() {
	return typeof window === 'undefined' ? 1 : (window.devicePixelRatio ?? 1);
}

export function snapToDevicePixels(cssPx: number) {
	const dpr = getDevicePixelRatio();

	return Math.round(cssPx * dpr) / dpr;
}

export function calculateNewZoomAndPanCoordinates(panZoom: PanZoom, event: WheelEvent) {
	let adjustedZoom = panZoom.zoom;

	if (isMacOS()) {
		panZoom.wheelZoomAccumulator = 0;
		const zoomFactor = Math.exp(-event.deltaY * 0.0018);
		adjustedZoom = Math.min(5, Math.max(panZoom.zoom * zoomFactor, 0.1));
	} else {
		// delta line shows up on a mouse with a wheel, the fallback is for a trackpad
		const rawDelta =
			event.deltaMode === WheelEvent.DOM_DELTA_LINE ? event.deltaY * 16 : event.deltaY;

		const deadzone = 2;
		if (Math.abs(rawDelta) < deadzone) return;

		const sensitivity = 0.0012;
		const zoomFactor = Math.exp(-rawDelta * sensitivity);

		const minZoom = 0.1;
		adjustedZoom = Math.min(5.0, Math.max(panZoom.zoom * zoomFactor, minZoom));
	}

	// ViewPort space coordinates
	const mouseX = event.clientX;
	const mouseY = event.clientY;

	panZoom.zoomAnchor = { x: mouseX, y: mouseY };

	// Find which canvas coordinate is under the mouse -> ViewPort space to canvas space
	const { x: canvasX, y: canvasY } = screenToCanvas(
		panZoom,
		panZoom.zoomAnchor.x,
		panZoom.zoomAnchor.y
	);

	// move from canvas space to screen space, using the latest zoomAnchor to
	// ensure we keep the same point under the mouse at all times
	panZoom.displacementVector.x = panZoom.zoomAnchor.x - canvasX * adjustedZoom;
	panZoom.displacementVector.y = panZoom.zoomAnchor.y - canvasY * adjustedZoom;

	panZoom.zoom = adjustedZoom;

	return;

	/*

     TLDR:

     - When we zoom, distances from the canvas origin scale. If a point was 400px from the origin and we zoom 1.1×,
     it's now 440px from the origin. But our mouse didn't move. To keep the point fixed under the mouse,
     I shift the origin 40px toward the mouse to compensate.


     === Maths ===

     Apply a transform:

       viewPortPos = canvasPos × zoom + pan (remember: scaled first, then pan. This matches what the CSS transforms are doing)

     Undo a transform:

       [It's very important we do this in a specific order or we won't get the original canvas pos as outlined above]

       canvasPos = (viewPortPos - pan) / zoom (getting the original number requires us to undo the scale then the translate i.e pan)

       Proof:

       viewPortPos = canvasPos × zoom + pan
       viewPortPos - pan = canvasPos x zoom
       (viewPortPos - pan) / zoom = canvasPos
       canvasPos = (viewPortPos - pan) / zoom

     === Full Explanation ===

     GOAL: We need to oeep the same canvas point under the mouse after zooming.

     Example:

     Initial Values -> Let zoom = 1.0, pan = (100, 50), mouse at Viewport (500, 300)

     Step 1: What canvas point is under the mouse? Convert the mouse coords from from Viewport space to canvas space

       canvasX = (mouseX - panX) / zoom = (500 - 100) / 1.0 = 400
       canvasY = (mouseY - panY) / zoom = (300 - 50) / 1.0 = 250

       The mouse is over canvas point (400, 250).

       Let's see what happens after the zoom: where would canvas point (400, 250) appear WITHOUT pan adjustment?

       A conversion from canvas space to viewport space:

       newZoom = 2.0,
       newViewPortX = canvasX × newZoom + panX = 400 × 2.0 + 100 = 900  ← mouse is at 500!
       newViewPortY = canvasY × newZoom + panY = 250 × 2.0 + 50 = 550   ← mouse is at 300!

       The point "slid away" from the mouse by (400, 250) pixels:

       x = 900 - 500 = 400 pixels
       y = 550 - 330 = 250 pixels

       But that's not right since we haven't moved the mouse! We'd end up zooming into a different point.

       And this is why then need to do step 2.
 ``
     Step 2: Solve for newPan so the canvas point stays at mouse position - ViewPort space coordinate is returned

       mouseX = canvasX × newZoom + newPanX (as the above equation)

     And then

       NOTE: This looks very similar to a canvas to viewport space formula, but it's NOT!
       It's NOT a coordinate conversion equation.

         newPanX = mouseX - canvasX × newZoom = 500 - 400 × 2.0 = 500 - 800 =  -300
         newPanY = mouseY - canvasY × newZoom = 300 - 250 × 2.0 = 300 - 500 = -200

       This equation is saying:

       "Given that I know `mouseX` (ViewPort), `canvasX` (the canvas point I want to stay put), and `newZoom`, what pan value do I need?"

       To get this pan value, it's a rearrangement of the canvas to viewport space equation to get the pan offset
       required when working in viewport space.

       let x = canvasX, mouseX = a, panX = b and zoom = c

         x = (a - b ) / c
         xc = a - b
         xc - a = -b
         b = a - xc

     Proof

       Does the canvas point (400, 250) now appear at the mouse position?

       newViewPortX = canvasX * newZoom + newPanX = 400 * 2.0 + (-300) = 800 - 300 = 500
       newViewPortY = canvasX * newZoom + newPanY = 250 * 2 + (-200) = 500 - 200 = 300

     Difference:

       (newViewPortX - mouseX, newViewPortY - mouseY) = (500 - 500, 300 - 300) = (0, 0)

   */

	// const zoomFactor = event.deltaY > 0 ? 0.94 : 1.06;

	// const maxZoom = 5.0;
	// const minZoom = 0.1;

	// // if I zoom in 5 times quickly, then the target zoom will have to be adjusted
	// // e.g. 1 * 1.1 = 1.1
	// // 1.1 * 1.1 = 1.21
	// // ...
	// // that then gets used as the zoom point to lerp towards within the animation frame
	// const adjustedZoom = Math.max(panZoom.targetZoom * zoomFactor, minZoom);
	// panZoom.targetZoom = Math.min(adjustedZoom, maxZoom);

	// // ViewPort space coordinates
	// const mouseX = event.clientX;
	// const mouseY = event.clientY;

	// panZoom.zoomAnchor = { x: mouseX, y: mouseY };

	// if (!panZoom.zoomAnimating) {
	// 	panZoom.zoomAnimating = true;
	// 	let lastTime: number | null = null;

	// 	function tick(timestamp: number) {
	// 		// STOP if we are no longer on the graph page
	// 		if (!!navigating.to) {
	// 			panZoom.zoomAnimating = false;
	// 			return;
	// 		}

	// 		if (lastTime === null) {
	// 			lastTime = timestamp;
	// 			requestAnimationFrame(tick);
	// 			return;
	// 		}

	// 		const deltaTime = (timestamp - lastTime) / 1000;

	// 		lastTime = timestamp;

	// 		// move our t value closer and closer towards 1.
	// 		const t = 1 - Math.exp(-zoomSmoothing * deltaTime);

	// 		// Find which canvas coordinate is under the mouse -> ViewPort space to canvas space
	// 		const { x: canvasX, y: canvasY } = screenToCanvas(
	// 			panZoom,
	// 			panZoom.zoomAnchor.x,
	// 			panZoom.zoomAnchor.y
	// 		);

	// 		// lerp towards the target zoom
	// 		panZoom.zoom = lerp(panZoom.zoom, panZoom.targetZoom, t);

	// 		// move from canvas space to screen space, using the latest zoomAnchor to
	// 		// ensure we keep the same point under the mouse at all times
	// 		panZoom.displacementVector.x = panZoom.zoomAnchor.x - canvasX * panZoom.zoom;
	// 		panZoom.displacementVector.y = panZoom.zoomAnchor.y - canvasY * panZoom.zoom;

	// 		if (Math.abs(panZoom.zoom - panZoom.targetZoom) > zoomThreshold) {
	// 			requestAnimationFrame(tick);
	// 		} else {
	// 			const url = new URL(page.url);
	// 			panZoom.zoom = panZoom.targetZoom;
	// 			panZoom.zoomAnimating = false;
	// 			url.searchParams.set('zoom', panZoom.zoom.toString());
	// 			goto(url, { replaceState: true });
	// 		}
	// 	}

	// 	requestAnimationFrame(tick);
	// }
}

function isMacOS() {
	return typeof navigator !== 'undefined' && navigator.platform.toLowerCase().includes('mac');
}

export function canvasToScreen(panZoom: PanZoom, canvasX: number, canvasY: number) {
	// apply the scale first, THEN the transform, just like CSS transforms
	return {
		x: canvasX * panZoom.zoom + panZoom.displacementVector.x,
		y: canvasY * panZoom.zoom + panZoom.displacementVector.y
	};
}

export function screenToCanvas(panZoom: PanZoom, screenX: number, screenY: number) {
	// we go backwards here to undo a css transform. undo the transform first, THEN undo the scale
	return {
		x: (screenX - panZoom.displacementVector.x) / panZoom.zoom,
		y: (screenY - panZoom.displacementVector.y) / panZoom.zoom
	};
}

export function rectToCanvas(panZoom: PanZoom, rect: DOMRect) {
	const topLeft = screenToCanvas(panZoom, rect.x, rect.y);
	return {
		x: topLeft.x,
		y: topLeft.y,
		width: rect.width / panZoom.zoom,
		height: rect.height / panZoom.zoom
	};
}

export function panToContent(panZoom: PanZoom, nodesMap: NodesMap) {
	if (nodesMap.size === 0) {
		return;
	}

	let sumX = 0;
	let sumY = 0;

	for (const [_, node] of nodesMap) {
		// get the center coordinate of every single node
		sumX += node.coordinates.x + NODE_SIZE / 2;
		sumY += node.coordinates.y + NODE_SIZE / 2;
	}

	// get the overall centroid based on an average
	const newMiddleX = sumX / nodesMap.size;
	const newMiddleY = sumY / nodesMap.size;

	const viewportWidth = window.innerWidth;
	const viewportHeight = window.innerHeight;

	const currentMiddleX = viewportWidth / 2;
	const currentMiddleY = viewportHeight / 2;

	// move from our current screen center over to a new center.
	panZoom.displacementVector.x = currentMiddleX - newMiddleX * panZoom.zoom;
	panZoom.displacementVector.y = currentMiddleY - newMiddleY * panZoom.zoom;

	page.url.searchParams.set('x', panZoom.displacementVector.x.toString());
	page.url.searchParams.set('y', panZoom.displacementVector.y.toString());
	goto(page.url, { replaceState: true });
}

export function isAnyNodeVisible(panZoom: PanZoom, nodesMap: NodesMap) {
	// treat the viewport as a giant rectangle
	const viewportWidth = window.innerWidth;
	const viewportHeight = window.innerHeight;
	for (const [_, node] of nodesMap) {
		// move from canvas space to screen space
		const nodeLeft = node.coordinates.x * panZoom.zoom + panZoom.displacementVector.x;
		const nodeTop = node.coordinates.y * panZoom.zoom + panZoom.displacementVector.y;
		const nodeRight = NODE_SIZE * panZoom.zoom + nodeLeft;
		const nodeBottom = NODE_SIZE * panZoom.zoom + nodeTop;

		// is this node at least partially visible on screen
		// remember: viewport starts at top left corner of the screen
		if (
			nodeRight > 0 && // the right side of the node has not disappeared off the left side of the screen
			nodeLeft < viewportWidth && // the left side of the node has not disappeared off the right side of the screen
			nodeBottom > 0 && // the bottom side of the node has not disappeared off the top of the screen
			nodeTop < viewportHeight // the top side of the node has not disappeared off the bottom of the screen
		) {
			return true;
		}
	}
	return false;
}

// https://en.wikipedia.org/wiki/Linear_interpolation#Programming_language_support
// simplified (1 - t) * a + t * b
// down to a + (b - a) * t for one less multiplication
const lerp = (current: number, end: number, t: number) => {
	return current + (end - current) * t;
};

export function lerpedInertia() {
	/*
  We're using a closure for this one as we if a user rapidly does panning from one point to another in quick
  succession we don't want anim frames to end up stacking up; we'd just end up with unnecessary lerps
  and url updates
*/
	let lastTime: number | null = null;
	let currentAnimFrame: number | null = null;

	function tick(
		panZoom: PanZoom,
		velocity: any,
		currentTimestamp: number,
		onStep?: (delta: { x: number; y: number }) => void
	) {
		if (!!navigating.to) {
			// no point in letting this tick over into another page it will cause bugs
			return;
		}
		if (lastTime === null) {
			lastTime = currentTimestamp;
		}

		// delta time is seconds / frame, we convert seconds to ms
		const deltaTime = (currentTimestamp - lastTime) / 1000;

		lastTime = currentTimestamp;

		const delta = {
			x: velocity.x * deltaTime,
			y: velocity.y * deltaTime
		};

		panZoom.screenSpaceDisplacementVector.x += delta.x;
		panZoom.screenSpaceDisplacementVector.y += delta.y;
		panZoom.displacementVector.x += delta.x;
		panZoom.displacementVector.y += delta.y;
		onStep?.(delta);

		const tValue = Math.min(5 * deltaTime, 1);
		// lerp to 0
		const xVelo = lerp(velocity.x, 0, tValue);
		const yVelo = lerp(velocity.y, 0, tValue);

		if (Math.abs(xVelo) > 0.5 || Math.abs(yVelo) > 0.5) {
			const newVelocity = {
				x: xVelo,
				y: yVelo
			};

			currentAnimFrame = requestAnimationFrame((timestamp) =>
				tick(panZoom, newVelocity, timestamp, onStep)
			);
		} else {
			page.url.searchParams.set('x', panZoom.displacementVector.x.toString());
			page.url.searchParams.set('y', panZoom.displacementVector.y.toString());
			goto(page.url, {
				replaceState: true
			});
		}
	}

	return {
		triggerLerp: (
			panZoom: PanZoom,
			startVelocity: { x: number; y: number },
			onStep?: (delta: { x: number; y: number }) => void
		) => {
			lastTime = null;
			currentAnimFrame = requestAnimationFrame((timestamp) =>
				tick(panZoom, startVelocity, timestamp, onStep)
			);
		},
		cancelLerp: () => {
			if (currentAnimFrame !== null) {
				cancelAnimationFrame(currentAnimFrame);
				currentAnimFrame = null;
			}
			lastTime = null;
		}
	};
}
