
from django.shortcuts import render, get_object_or_404
from django.db.models import Q
from .models import Business, Category


def home(request):
    categories = Category.objects.all()

    query = request.GET.get('q', '').strip()
    category_id = request.GET.get('category', '').strip()

    businesses = Business.objects.filter(
        is_active=True
    ).select_related('category', 'owner')

    # Search businesses
    if query:
        businesses = businesses.filter(
            Q(name__icontains=query) |
            Q(description__icontains=query) |
            Q(address__icontains=query) |
            Q(ward__icontains=query) |
            Q(category__name__icontains=query)
        )

    # Filter by category
    selected_category = None

    if category_id.isdigit():
        selected_category = Category.objects.filter(
            pk=int(category_id)
        ).first()

        if selected_category:
            businesses = businesses.filter(
                category=selected_category
            )

    businesses = businesses.order_by('-created_at')[:6]

    context = {
        'categories': categories,
        'businesses': businesses,
        'query': query,
        'selected_category': selected_category,
    }

    return render(request, 'businesses/home.html', context)


def business_detail(request, pk):
    business = get_object_or_404(
        Business.objects.select_related('category', 'owner'),
        pk=pk,
        is_active=True
    )

    reviews = business.reviews.select_related('user').all()

    context = {
        'business': business,
        'reviews': reviews,
    }

    return render(
        request,
        'businesses/business_detail.html',
        context
    )

